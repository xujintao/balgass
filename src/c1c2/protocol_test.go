package c1c2

import (
	"bytes"
	"encoding/binary"
	"math/rand"
	"testing"

	"github.com/xujintao/balgass/src/c1c2/crypto"
	"github.com/xujintao/balgass/src/c1c2/twister"
	"github.com/xujintao/balgass/src/c1c2/xor"
)

// buildClientFrame simulates the exact client C2S pipeline from src/client-main-exe/network/packet.go:
//   1. Write C1/C2 header + opcode + payload
//   2. XOR32 payload (if needxor)
//   3. PacketTwister.Twist(opcode, payload) (if needxor)
//   4. If wrap: overwrite len byte with serial++, encrypt [serial, opcode, payload], wrap as C3/C4
func buildClientFrame(t *testing.T, kind byte, opcode byte, payload []byte, needxor bool, wrap bool, encState *crypto.State, serial *byte) []byte {
	t.Helper()
	var frame []byte
	var hdrSize int
	if kind == 0xC1 {
		hdrSize = 3
		frame = make([]byte, 3+len(payload))
		frame[0] = 0xC1
		frame[1] = byte(len(frame))
		frame[2] = opcode
		copy(frame[3:], payload)
	} else {
		hdrSize = 4
		frame = make([]byte, 4+len(payload))
		frame[0] = 0xC2
		binary.BigEndian.PutUint16(frame[1:3], uint16(len(frame)))
		frame[3] = opcode
		copy(frame[4:], payload)
	}

	if needxor {
		if len(frame) > hdrSize {
			xor.Enc(frame, hdrSize, len(frame)-1)
		}
		twister.Twist(opcode, frame[hdrSize:])
	}

	if !wrap {
		return frame
	}

	// SendPacketData (0x00439420): offset = 1 for C1, 2 for C2.
	offset := 1
	if kind != 0xC1 {
		offset = 2
	}
	frame[offset] = *serial
	*serial++
	enc, err := encState.Encrypt(frame[offset:])
	if err != nil {
		t.Fatalf("client encrypt: %v", err)
	}
	if len(enc) < 0x100 && kind == 0xC1 && len(enc)+2 <= 0xFF {
		out := make([]byte, 2+len(enc))
		out[0] = 0xC3
		out[1] = byte(len(out))
		copy(out[2:], enc)
		return out
	}
	out := make([]byte, 3+len(enc))
	out[0] = 0xC4
	binary.BigEndian.PutUint16(out[1:3], uint16(len(out)))
	copy(out[3:], enc)
	return out
}

func TestC2SRoundTripAllFrameTypes(t *testing.T) {
	rng := rand.New(rand.NewSource(99))
	clientEnc := crypto.NewState()
	serverSt := newConnCrypto()
	var clientSerial byte = 7 // non-zero initial serial (global packetSequence)

	// Opcodes including twisted ones (0xF1, 0xF3, 0x0E, 0x01, 0x19) and untwisted (0xF4).
	opcodes := []byte{0xF1, 0xF3, 0x0E, 0x01, 0x19, 0xF4}

	for i := 0; i < 2500; i++ {
		op := opcodes[i%len(opcodes)]
		wrap := i%2 == 0
		needxor := op != 0xF4
		kind := byte(0xC1)
		payLen := rng.Intn(40)
		if i%17 == 0 {
			kind = 0xC2
			payLen = 260 + rng.Intn(100)
		}
		payload := make([]byte, payLen)
		rng.Read(payload)

		wire := buildClientFrame(t, kind, op, payload, needxor, wrap, clientEnc, &clientSerial)
		req, err := parseFrame(wire, needxor, serverSt)
		if err != nil {
			t.Fatalf("pkt %d (kind=%x op=%x wrap=%v len=%d): %v", i, kind, op, wrap, payLen, err)
		}
		if req.Encrypt != wrap {
			t.Fatalf("pkt %d: Encrypt=%v want %v", i, req.Encrypt, wrap)
		}
		wantBody := append([]byte{op}, payload...)
		if !bytes.Equal(req.Body, wantBody) {
			t.Fatalf("pkt %d (kind=%x op=%x wrap=%v len=%d) body mismatch", i, kind, op, wrap, payLen)
		}
	}
}

func TestS2CRoundTripAndAutoUpgradeC4(t *testing.T) {
	serverSt := newConnCrypto()
	clientDec := crypto.NewState()
	var clientRecvSerial byte

	cases := []struct {
		flag byte
		body []byte
		want byte
	}{
		{0xC1, []byte{0xF1, 0x00, 0x01}, 0xC1},
		{0xC2, append([]byte{0xF4, 0x06}, make([]byte, 300)...), 0xC2},
		{0xC3, []byte{0xF1, 0x02, 0x00}, 0xC3},
		{0xC3, append([]byte{0xF3, 0x03}, make([]byte, 250)...), 0xC4}, // auto-upgrade > 0xFF
		{0xC4, append([]byte{0xF3, 0x04}, make([]byte, 400)...), 0xC4},
	}

	for i, tc := range cases {
		var res Response
		res.WriteHead(tc.flag).Write(tc.body)
		wire, err := newFrame(&res, serverSt)
		if err != nil {
			t.Fatalf("case %d newFrame: %v", i, err)
		}
		if wire[0] != tc.want {
			t.Fatalf("case %d: wire flag=0x%02X want 0x%02X", i, wire[0], tc.want)
		}
		if tc.want == 0xC1 || tc.want == 0xC2 {
			hdr := 2
			if tc.want == 0xC2 {
				hdr = 3
			}
			if !bytes.Equal(wire[hdr:], tc.body) {
				t.Fatalf("case %d plaintext body mismatch", i)
			}
			continue
		}
		hdr := 2
		if tc.want == 0xC4 {
			hdr = 3
		}
		plain, err := clientDec.Decrypt(wire[hdr:])
		if err != nil {
			t.Fatalf("case %d client decrypt: %v", i, err)
		}
		if plain[0] != clientRecvSerial {
			t.Fatalf("case %d serial=%d want %d", i, plain[0], clientRecvSerial)
		}
		clientRecvSerial++
		if !bytes.Equal(plain[1:], tc.body) {
			t.Fatalf("case %d decrypted body mismatch", i)
		}
	}
}

func TestUDPPlaintextAndRejectEncrypted(t *testing.T) {
	// UDP register packet (opcode 0x01, payload >= 4 bytes) must NOT be twisted when needxor=false.
	frame := []byte{0xC1, 0x0B, 0x01, 0xAA, 0xBB, 0xCC, 0xDD, 0x11, 0x22, 0x33, 0x44}
	req, err := parseFrame(append([]byte(nil), frame...), false, nil)
	if err != nil {
		t.Fatalf("udp plain parseFrame: %v", err)
	}
	if !bytes.Equal(req.Body, frame[2:]) {
		t.Fatalf("udp body modified: got %x want %x", req.Body, frame[2:])
	}

	// Encrypted frame with nil state must error.
	if _, err := parseFrame([]byte{0xC3, 0x05, 0x01, 0x02, 0x03}, false, nil); err == nil {
		t.Fatal("expected error for C3 without crypto state")
	}
}
