package cryptopp

import (
	"crypto/cipher"
	"encoding/binary"
	"math/bits"
)

const (
	rcMagicP   uint32 = 0xb7e15163
	rcMagicQ   uint32 = 0x9e3779b9
	rc5Default        = 16 // Crypto++ RC5::DEFAULT_ROUNDS = 16
)

type rc5Cipher struct {
	r      int
	sTable []uint32
}

func NewRC5(key []byte) (cipher.Block, error) {
	return NewRC5Rounds(key, rc5Default)
}

func NewRC5Rounds(key []byte, rounds int) (cipher.Block, error) {
	sLen := 2 * (rounds + 1)
	s := make([]uint32, sLen)
	c := (len(key) + 3) / 4
	if c == 0 {
		c = 1
	}
	l := make([]uint32, c)
	for i := 0; i < len(key); i++ {
		l[i/4] |= uint32(key[i]) << (8 * uint(i%4))
	}

	s[0] = rcMagicP
	for j := 1; j < sLen; j++ {
		s[j] = s[j-1] + rcMagicQ
	}

	n := sLen
	if c > n {
		n = c
	}
	n *= 3

	var a, b uint32
	for h := 0; h < n; h++ {
		a = bits.RotateLeft32(s[h%sLen]+a+b, 3)
		s[h%sLen] = a
		b = bits.RotateLeft32(l[h%c]+a+b, int((a+b)&31))
		l[h%c] = b
	}
	return &rc5Cipher{r: rounds, sTable: s}, nil
}

func (c *rc5Cipher) BlockSize() int { return 8 }

func (c *rc5Cipher) Encrypt(dst, src []byte) {
	a := binary.LittleEndian.Uint32(src[0:4]) + c.sTable[0]
	b := binary.LittleEndian.Uint32(src[4:8]) + c.sTable[1]
	for i := 0; i < c.r; i++ {
		a = bits.RotateLeft32(a^b, int(b&31)) + c.sTable[2*i+2]
		b = bits.RotateLeft32(a^b, int(a&31)) + c.sTable[2*i+3]
	}
	binary.LittleEndian.PutUint32(dst[0:4], a)
	binary.LittleEndian.PutUint32(dst[4:8], b)
}

func (c *rc5Cipher) Decrypt(dst, src []byte) {
	a := binary.LittleEndian.Uint32(src[0:4])
	b := binary.LittleEndian.Uint32(src[4:8])
	for i := c.r; i > 0; i-- {
		b = bits.RotateLeft32(b-c.sTable[2*i+1], -int(a&31)) ^ a
		a = bits.RotateLeft32(a-c.sTable[2*i], -int(b&31)) ^ b
	}
	b -= c.sTable[1]
	a -= c.sTable[0]
	binary.LittleEndian.PutUint32(dst[0:4], a)
	binary.LittleEndian.PutUint32(dst[4:8], b)
}
