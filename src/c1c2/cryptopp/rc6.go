package cryptopp

import (
	"crypto/cipher"
	"encoding/binary"
	"math/bits"
)

const rc6Default = 20 // Crypto++ RC6::DEFAULT_ROUNDS = 20

type rc6Cipher struct {
	r      int
	sTable []uint32
}

func NewRC6(key []byte) (cipher.Block, error) {
	return NewRC6Rounds(key, rc6Default)
}

func NewRC6Rounds(key []byte, rounds int) (cipher.Block, error) {
	sLen := 2 * (rounds + 2)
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
	return &rc6Cipher{r: rounds, sTable: s}, nil
}

func (c *rc6Cipher) BlockSize() int { return 16 }

func (c *rc6Cipher) Encrypt(dst, src []byte) {
	a := binary.LittleEndian.Uint32(src[0:4])
	b := binary.LittleEndian.Uint32(src[4:8]) + c.sTable[0]
	cc := binary.LittleEndian.Uint32(src[8:12])
	d := binary.LittleEndian.Uint32(src[12:16]) + c.sTable[1]

	for i := 0; i < c.r; i++ {
		t := bits.RotateLeft32(b*(2*b+1), 5)
		u := bits.RotateLeft32(d*(2*d+1), 5)
		a = bits.RotateLeft32(a^t, int(u&31)) + c.sTable[2*i+2]
		cc = bits.RotateLeft32(cc^u, int(t&31)) + c.sTable[2*i+3]
		a, b, cc, d = b, cc, d, a
	}

	a += c.sTable[2*c.r+2]
	cc += c.sTable[2*c.r+3]

	binary.LittleEndian.PutUint32(dst[0:4], a)
	binary.LittleEndian.PutUint32(dst[4:8], b)
	binary.LittleEndian.PutUint32(dst[8:12], cc)
	binary.LittleEndian.PutUint32(dst[12:16], d)
}

func (c *rc6Cipher) Decrypt(dst, src []byte) {
	a := binary.LittleEndian.Uint32(src[0:4]) - c.sTable[2*c.r+2]
	b := binary.LittleEndian.Uint32(src[4:8])
	cc := binary.LittleEndian.Uint32(src[8:12]) - c.sTable[2*c.r+3]
	d := binary.LittleEndian.Uint32(src[12:16])

	for i := c.r - 1; i >= 0; i-- {
		a, b, cc, d = d, a, b, cc
		u := bits.RotateLeft32(d*(2*d+1), 5)
		t := bits.RotateLeft32(b*(2*b+1), 5)
		cc = bits.RotateLeft32(cc-c.sTable[2*i+3], -int(t&31)) ^ u
		a = bits.RotateLeft32(a-c.sTable[2*i+2], -int(u&31)) ^ t
	}

	d -= c.sTable[1]
	b -= c.sTable[0]

	binary.LittleEndian.PutUint32(dst[0:4], a)
	binary.LittleEndian.PutUint32(dst[4:8], b)
	binary.LittleEndian.PutUint32(dst[8:12], cc)
	binary.LittleEndian.PutUint32(dst[12:16], d)
}
