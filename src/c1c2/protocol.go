package c1c2

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"

	"github.com/xujintao/balgass/src/c1c2/crypto"
	"github.com/xujintao/balgass/src/c1c2/twister"
	"github.com/xujintao/balgass/src/c1c2/xor"
)

func Hex2string(src []byte) string {
	dst := make([]byte, 2*len(src))
	hex.Encode(dst, src)
	buf := new(bytes.Buffer)
	for len(dst) > 0 {
		buf.Write(dst[:2])
		buf.WriteByte(' ')
		dst = dst[2:]
	}
	return buf.String()
}

// Request represents a request received by a server.
type Request struct {
	Body    []uint8
	Encrypt bool
}

// Response represents the response from a request.
type Response struct {
	flag uint8
	body []uint8
}

// WriteHead sets the frame flag (0xC1/0xC2/0xC3/0xC4).
func (r *Response) WriteHead(flag uint8) *Response {
	r.flag = flag
	return r
}

// Write sets the response body (opcode + payload).
func (r *Response) Write(buf []byte) *Response {
	r.body = buf
	return r
}

func (r *Response) Body() []byte {
	return r.body
}

type connCrypto struct {
	recv       *crypto.State
	send       *crypto.State
	recvSerial byte
	recvInit   bool
	sendSerial byte
}

func newConnCrypto() *connCrypto {
	return &connCrypto{
		recv: crypto.NewState(),
		send: crypto.NewState(),
	}
}

// readFrame reads a single C1/C2/C3/C4 frame from bufio.Reader.
func readFrame(br *bufio.Reader) ([]byte, error) {
	for {
		frameHead, err := br.Peek(1)
		if err != nil {
			return nil, err
		}
		flag := frameHead[0]
		switch flag {
		case 0xC1, 0xC2, 0xC3, 0xC4:
		default:
			br.ReadByte() // discard invalid frame guide flag
			continue
		}

		frameHead, err = br.Peek(3)
		if err != nil {
			return nil, err
		}
		flag = frameHead[0]
		size := 0
		switch flag {
		case 0xC1, 0xC3:
			size = int(frameHead[1])
		case 0xC2, 0xC4:
			size = int(binary.BigEndian.Uint16(frameHead[1:]))
		}
		if size < 3 {
			br.ReadByte()
			continue
		}

		if _, err := br.Peek(size); err != nil {
			return nil, err
		}
		frame := make([]byte, size)
		if _, err := br.Read(frame); err != nil {
			return nil, err
		}
		return frame, nil
	}
}

// parseFrame parses a raw frame into a Request.
// For C3/C4 frames, st must be non-nil to decrypt and track per-connection state.
// When needxor is true, PacketTwister Untwist and XOR32 decode are applied in order.
func parseFrame(frame []byte, needxor bool, st *connCrypto) (*Request, error) {
	if len(frame) < 3 {
		return nil, fmt.Errorf("frame too short: %d", len(frame))
	}
	flag := frame[0]
	var enc bool

	switch flag {
	case 0xC3, 0xC4:
		if st == nil {
			return nil, errors.New("encrypted frame requires crypto state")
		}
		hdrLen := 2
		if flag == 0xC4 {
			hdrLen = 3
		}
		if len(frame) <= hdrLen {
			return nil, fmt.Errorf("encrypted frame too short: %d", len(frame))
		}
		plain, err := st.recv.Decrypt(frame[hdrLen:])
		if err != nil {
			return nil, fmt.Errorf("decrypt failed, %s, frame: %s", err.Error(), Hex2string(frame))
		}
		if len(plain) < 2 {
			return nil, fmt.Errorf("decrypted payload too short: %d", len(plain))
		}
		serial := plain[0]
		if st.recvInit && serial != st.recvSerial {
			slog.Warn("c1c2 recv serial mismatch", "expected", st.recvSerial, "got", serial)
		}
		st.recvSerial = serial + 1
		st.recvInit = true

		body := plain[1:] // opcode + payload
		if flag == 0xC3 {
			rebuilt := make([]byte, 2+len(body))
			rebuilt[0] = 0xC1
			rebuilt[1] = byte(len(rebuilt))
			copy(rebuilt[2:], body)
			frame = rebuilt
			flag = 0xC1
		} else {
			rebuilt := make([]byte, 3+len(body))
			rebuilt[0] = 0xC2
			binary.BigEndian.PutUint16(rebuilt[1:3], uint16(len(rebuilt)))
			copy(rebuilt[3:], body)
			frame = rebuilt
			flag = 0xC2
		}
		enc = true
	case 0xC1, 0xC2:
	default:
		return nil, fmt.Errorf("invalid flag: %02x", flag)
	}

	hdrSize := 3
	if flag == 0xC2 {
		hdrSize = 4
	}
	if len(frame) < hdrSize {
		return nil, fmt.Errorf("frame shorter than header: %d", len(frame))
	}

	if needxor {
		opcode := frame[hdrSize-1]
		twister.Untwist(opcode, frame[hdrSize:])
		if len(frame) > hdrSize {
			xor.Dec(frame, hdrSize, len(frame)-1)
		}
	}

	return &Request{
		Body:    frame[hdrSize-1:],
		Encrypt: enc,
	}, nil
}

// newFrame marshals a Response into a wire frame.
// For C3/C4 frames, st must be non-nil to prepend the S2C serial and encrypt.
func newFrame(res *Response, st *connCrypto) ([]byte, error) {
	flag := res.flag
	var body []byte

	switch flag {
	case 0xC1, 0xC2:
		body = res.body
	case 0xC3, 0xC4:
		if st == nil {
			return nil, errors.New("encrypted response requires crypto state")
		}
		plain := make([]byte, 1+len(res.body))
		plain[0] = st.sendSerial
		copy(plain[1:], res.body)
		st.sendSerial++

		enc, err := st.send.Encrypt(plain)
		if err != nil {
			return nil, err
		}
		body = enc
		if flag == 0xC3 && len(body)+2 > 0xFF {
			flag = 0xC4
		}
	default:
		return nil, fmt.Errorf("invalid flag: %02x", flag)
	}

	if flag == 0xC1 || flag == 0xC3 {
		total := 2 + len(body)
		if total > 0xFF {
			return nil, fmt.Errorf("frame size %d exceeds 0xFF for flag 0x%02x", total, flag)
		}
		frame := make([]byte, total)
		frame[0] = flag
		frame[1] = byte(total)
		copy(frame[2:], body)
		return frame, nil
	}

	total := 3 + len(body)
	if total > 0xFFFF {
		return nil, fmt.Errorf("frame size %d exceeds 0xFFFF for flag 0x%02x", total, flag)
	}
	frame := make([]byte, total)
	frame[0] = flag
	binary.BigEndian.PutUint16(frame[1:3], uint16(total))
	copy(frame[3:], body)
	return frame, nil
}
