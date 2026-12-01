package cryptopp

import (
	"crypto/cipher"
	"encoding/binary"
	"errors"
)

const (
	ideaRounds = 8
	ideaKeyLen = 6*ideaRounds + 4
)

type ideaCipher struct {
	ek [ideaKeyLen]uint16
	dk [ideaKeyLen]uint16
}

func ideaMul(a, b uint16) uint16 {
	p := uint32(a) * uint32(b)
	if p != 0 {
		p = (p & 0xffff) - (p >> 16)
		return uint16(p) - uint16(p>>16)
	}
	return 1 - a - b
}

func ideaMulInv(x uint16) uint16 {
	y := x
	for i := 0; i < 15; i++ {
		y = ideaMul(y, y)
		y = ideaMul(y, x)
	}
	return y
}

func NewIDEA(key []byte) (cipher.Block, error) {
	if len(key) < 16 {
		return nil, errors.New("cryptopp: invalid IDEA key length")
	}
	c := &ideaCipher{}
	for i := 0; i < 8; i++ {
		c.ek[i] = binary.BigEndian.Uint16(key[2*i:])
	}
	for i := 8; i < ideaKeyLen; i++ {
		j := (i &^ 7) - 8
		c.ek[i] = (c.ek[j+(i+1)%8] << 9) | (c.ek[j+(i+2)%8] >> 7)
	}

	for i := 0; i < ideaRounds; i++ {
		inc := 0
		if i > 0 {
			inc = 1
		}
		c.dk[i*6+0] = ideaMulInv(c.ek[(ideaRounds-i)*6+0])
		c.dk[i*6+1] = -c.ek[(ideaRounds-i)*6+1+inc]
		c.dk[i*6+2] = -c.ek[(ideaRounds-i)*6+2-inc]
		c.dk[i*6+3] = ideaMulInv(c.ek[(ideaRounds-i)*6+3])
		c.dk[i*6+4] = c.ek[(ideaRounds-1-i)*6+4]
		c.dk[i*6+5] = c.ek[(ideaRounds-1-i)*6+5]
	}
	c.dk[ideaRounds*6+0] = ideaMulInv(c.ek[0])
	c.dk[ideaRounds*6+1] = -c.ek[1]
	c.dk[ideaRounds*6+2] = -c.ek[2]
	c.dk[ideaRounds*6+3] = ideaMulInv(c.ek[3])

	return c, nil
}

func (c *ideaCipher) BlockSize() int { return 8 }

func ideaProcess(k *[ideaKeyLen]uint16, dst, src []byte) {
	x0 := binary.BigEndian.Uint16(src[0:2])
	x1 := binary.BigEndian.Uint16(src[2:4])
	x2 := binary.BigEndian.Uint16(src[4:6])
	x3 := binary.BigEndian.Uint16(src[6:8])

	for i := 0; i < ideaRounds; i++ {
		x0 = ideaMul(x0, k[i*6+0])
		x1 += k[i*6+1]
		x2 += k[i*6+2]
		x3 = ideaMul(x3, k[i*6+3])
		t0 := ideaMul(x0^x2, k[i*6+4])
		t1 := ideaMul(t0+(x1^x3), k[i*6+5])
		t0 += t1
		x0 ^= t1
		x3 ^= t0
		t0 ^= x1
		x1 = x2 ^ t1
		x2 = t0
	}

	x0 = ideaMul(x0, k[ideaRounds*6+0])
	x2 += k[ideaRounds*6+1]
	x1 += k[ideaRounds*6+2]
	x3 = ideaMul(x3, k[ideaRounds*6+3])

	binary.BigEndian.PutUint16(dst[0:2], x0)
	binary.BigEndian.PutUint16(dst[2:4], x2)
	binary.BigEndian.PutUint16(dst[4:6], x1)
	binary.BigEndian.PutUint16(dst[6:8], x3)
}

func (c *ideaCipher) Encrypt(dst, src []byte) { ideaProcess(&c.ek, dst, src) }
func (c *ideaCipher) Decrypt(dst, src []byte) { ideaProcess(&c.dk, dst, src) }
