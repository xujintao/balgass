package cryptopp

import (
	"crypto/cipher"
	"encoding/binary"
	"errors"
)

var skipjackFTable = [256]byte{
	0xa3, 0xd7, 0x09, 0x83, 0xf8, 0x48, 0xf6, 0xf4, 0xb3, 0x21, 0x15, 0x78, 0x99, 0xb1, 0xaf, 0xf9,
	0xe7, 0x2d, 0x4d, 0x8a, 0xce, 0x4c, 0xca, 0x2e, 0x52, 0x95, 0xd9, 0x1e, 0x4e, 0x38, 0x44, 0x28,
	0x0a, 0xdf, 0x02, 0xa0, 0x17, 0xf1, 0x60, 0x68, 0x12, 0xb7, 0x7a, 0xc3, 0xe9, 0xfa, 0x3d, 0x53,
	0x96, 0x84, 0x6b, 0xba, 0xf2, 0x63, 0x9a, 0x19, 0x7c, 0xae, 0xe5, 0xf5, 0xf7, 0x16, 0x6a, 0xa2,
	0x39, 0xb6, 0x7b, 0x0f, 0xc1, 0x93, 0x81, 0x1b, 0xee, 0xb4, 0x1a, 0xea, 0xd0, 0x91, 0x2f, 0xb8,
	0x55, 0xb9, 0xda, 0x85, 0x3f, 0x41, 0xbf, 0xe0, 0x5a, 0x58, 0x80, 0x5f, 0x66, 0x0b, 0xd8, 0x90,
	0x35, 0xd5, 0xc0, 0xa7, 0x33, 0x06, 0x65, 0x69, 0x45, 0x00, 0x94, 0x56, 0x6d, 0x98, 0x9b, 0x76,
	0x97, 0xfc, 0xb2, 0xc2, 0xb0, 0xfe, 0xdb, 0x20, 0xe1, 0xeb, 0xd6, 0xe4, 0xdd, 0x47, 0x4a, 0x1d,
	0x42, 0xed, 0x9e, 0x6e, 0x49, 0x3c, 0xcd, 0x43, 0x27, 0xd2, 0x07, 0xd4, 0xde, 0xc7, 0x67, 0x18,
	0x89, 0xcb, 0x30, 0x1f, 0x8d, 0xc6, 0x8f, 0xaa, 0xc8, 0x74, 0xdc, 0xc9, 0x5d, 0x5c, 0x31, 0xa4,
	0x70, 0x88, 0x61, 0x2c, 0x9f, 0x0d, 0x2b, 0x87, 0x50, 0x82, 0x54, 0x64, 0x26, 0x7d, 0x03, 0x40,
	0x34, 0x4b, 0x1c, 0x73, 0xd1, 0xc4, 0xfd, 0x3b, 0xcc, 0xfb, 0x7f, 0xab, 0xe6, 0x3e, 0x5b, 0xa5,
	0xad, 0x04, 0x23, 0x9c, 0x14, 0x51, 0x22, 0xf0, 0x29, 0x79, 0x71, 0x7e, 0xff, 0x8c, 0x0e, 0xe2,
	0x0c, 0xef, 0xbc, 0x72, 0x75, 0x6f, 0x37, 0xa1, 0xec, 0xd3, 0x8e, 0x62, 0x8b, 0x86, 0x10, 0xe8,
	0x08, 0x77, 0x11, 0xbe, 0x92, 0x4f, 0x24, 0xc5, 0x32, 0x36, 0x9d, 0xcf, 0xf3, 0xa6, 0xbb, 0xac,
	0x5e, 0x6c, 0xa9, 0x13, 0x57, 0x25, 0xb5, 0xe3, 0xbd, 0xa8, 0x3a, 0x01, 0x05, 0x59, 0x2a, 0x46,
}

type skipjackCipher struct {
	tab [10][256]byte
}

func NewSkipjack(key []byte) (cipher.Block, error) {
	if len(key) < 10 {
		return nil, errors.New("cryptopp: invalid Skipjack key length")
	}
	c := &skipjackCipher{}
	for i := 0; i < 10; i++ {
		k := key[9-i]
		for b := 0; b < 256; b++ {
			c.tab[i][b] = skipjackFTable[byte(b)^k]
		}
	}
	return c, nil
}

func (c *skipjackCipher) BlockSize() int { return 8 }

func (c *skipjackCipher) g(w uint16, i, j, k, l int) uint16 {
	w ^= uint16(c.tab[i][w&0xff]) << 8
	w ^= uint16(c.tab[j][w>>8])
	w ^= uint16(c.tab[k][w&0xff]) << 8
	w ^= uint16(c.tab[l][w>>8])
	return w
}

func (c *skipjackCipher) h(w uint16, i, j, k, l int) uint16 {
	w ^= uint16(c.tab[l][w>>8])
	w ^= uint16(c.tab[k][w&0xff]) << 8
	w ^= uint16(c.tab[j][w>>8])
	w ^= uint16(c.tab[i][w&0xff]) << 8
	return w
}

func (c *skipjackCipher) Encrypt(dst, src []byte) {
	w4 := binary.LittleEndian.Uint16(src[0:2])
	w3 := binary.LittleEndian.Uint16(src[2:4])
	w2 := binary.LittleEndian.Uint16(src[4:6])
	w1 := binary.LittleEndian.Uint16(src[6:8])

	// Rule A
	w1 = c.g(w1, 0, 1, 2, 3); w4 ^= w1 ^ 1
	w4 = c.g(w4, 4, 5, 6, 7); w3 ^= w4 ^ 2
	w3 = c.g(w3, 8, 9, 0, 1); w2 ^= w3 ^ 3
	w2 = c.g(w2, 2, 3, 4, 5); w1 ^= w2 ^ 4
	w1 = c.g(w1, 6, 7, 8, 9); w4 ^= w1 ^ 5
	w4 = c.g(w4, 0, 1, 2, 3); w3 ^= w4 ^ 6
	w3 = c.g(w3, 4, 5, 6, 7); w2 ^= w3 ^ 7
	w2 = c.g(w2, 8, 9, 0, 1); w1 ^= w2 ^ 8

	// Rule B
	w2 ^= w1 ^ 9;  w1 = c.g(w1, 2, 3, 4, 5)
	w1 ^= w4 ^ 10; w4 = c.g(w4, 6, 7, 8, 9)
	w4 ^= w3 ^ 11; w3 = c.g(w3, 0, 1, 2, 3)
	w3 ^= w2 ^ 12; w2 = c.g(w2, 4, 5, 6, 7)
	w2 ^= w1 ^ 13; w1 = c.g(w1, 8, 9, 0, 1)
	w1 ^= w4 ^ 14; w4 = c.g(w4, 2, 3, 4, 5)
	w4 ^= w3 ^ 15; w3 = c.g(w3, 6, 7, 8, 9)
	w3 ^= w2 ^ 16; w2 = c.g(w2, 0, 1, 2, 3)

	// Rule A
	w1 = c.g(w1, 4, 5, 6, 7); w4 ^= w1 ^ 17
	w4 = c.g(w4, 8, 9, 0, 1); w3 ^= w4 ^ 18
	w3 = c.g(w3, 2, 3, 4, 5); w2 ^= w3 ^ 19
	w2 = c.g(w2, 6, 7, 8, 9); w1 ^= w2 ^ 20
	w1 = c.g(w1, 0, 1, 2, 3); w4 ^= w1 ^ 21
	w4 = c.g(w4, 4, 5, 6, 7); w3 ^= w4 ^ 22
	w3 = c.g(w3, 8, 9, 0, 1); w2 ^= w3 ^ 23
	w2 = c.g(w2, 2, 3, 4, 5); w1 ^= w2 ^ 24

	// Rule B
	w2 ^= w1 ^ 25; w1 = c.g(w1, 6, 7, 8, 9)
	w1 ^= w4 ^ 26; w4 = c.g(w4, 0, 1, 2, 3)
	w4 ^= w3 ^ 27; w3 = c.g(w3, 4, 5, 6, 7)
	w3 ^= w2 ^ 28; w2 = c.g(w2, 8, 9, 0, 1)
	w2 ^= w1 ^ 29; w1 = c.g(w1, 2, 3, 4, 5)
	w1 ^= w4 ^ 30; w4 = c.g(w4, 6, 7, 8, 9)
	w4 ^= w3 ^ 31; w3 = c.g(w3, 0, 1, 2, 3)
	w3 ^= w2 ^ 32; w2 = c.g(w2, 4, 5, 6, 7)

	binary.LittleEndian.PutUint16(dst[0:2], w4)
	binary.LittleEndian.PutUint16(dst[2:4], w3)
	binary.LittleEndian.PutUint16(dst[4:6], w2)
	binary.LittleEndian.PutUint16(dst[6:8], w1)
}

func (c *skipjackCipher) Decrypt(dst, src []byte) {
	w4 := binary.LittleEndian.Uint16(src[0:2])
	w3 := binary.LittleEndian.Uint16(src[2:4])
	w2 := binary.LittleEndian.Uint16(src[4:6])
	w1 := binary.LittleEndian.Uint16(src[6:8])

	// Rule A^-1
	w2 = c.h(w2, 4, 5, 6, 7); w3 ^= w2 ^ 32
	w3 = c.h(w3, 0, 1, 2, 3); w4 ^= w3 ^ 31
	w4 = c.h(w4, 6, 7, 8, 9); w1 ^= w4 ^ 30
	w1 = c.h(w1, 2, 3, 4, 5); w2 ^= w1 ^ 29
	w2 = c.h(w2, 8, 9, 0, 1); w3 ^= w2 ^ 28
	w3 = c.h(w3, 4, 5, 6, 7); w4 ^= w3 ^ 27
	w4 = c.h(w4, 0, 1, 2, 3); w1 ^= w4 ^ 26
	w1 = c.h(w1, 6, 7, 8, 9); w2 ^= w1 ^ 25

	// Rule B^-1
	w1 ^= w2 ^ 24; w2 = c.h(w2, 2, 3, 4, 5)
	w2 ^= w3 ^ 23; w3 = c.h(w3, 8, 9, 0, 1)
	w3 ^= w4 ^ 22; w4 = c.h(w4, 4, 5, 6, 7)
	w4 ^= w1 ^ 21; w1 = c.h(w1, 0, 1, 2, 3)
	w1 ^= w2 ^ 20; w2 = c.h(w2, 6, 7, 8, 9)
	w2 ^= w3 ^ 19; w3 = c.h(w3, 2, 3, 4, 5)
	w3 ^= w4 ^ 18; w4 = c.h(w4, 8, 9, 0, 1)
	w4 ^= w1 ^ 17; w1 = c.h(w1, 4, 5, 6, 7)

	// Rule A^-1
	w2 = c.h(w2, 0, 1, 2, 3); w3 ^= w2 ^ 16
	w3 = c.h(w3, 6, 7, 8, 9); w4 ^= w3 ^ 15
	w4 = c.h(w4, 2, 3, 4, 5); w1 ^= w4 ^ 14
	w1 = c.h(w1, 8, 9, 0, 1); w2 ^= w1 ^ 13
	w2 = c.h(w2, 4, 5, 6, 7); w3 ^= w2 ^ 12
	w3 = c.h(w3, 0, 1, 2, 3); w4 ^= w3 ^ 11
	w4 = c.h(w4, 6, 7, 8, 9); w1 ^= w4 ^ 10
	w1 = c.h(w1, 2, 3, 4, 5); w2 ^= w1 ^ 9

	// Rule B^-1
	w1 ^= w2 ^ 8; w2 = c.h(w2, 8, 9, 0, 1)
	w2 ^= w3 ^ 7; w3 = c.h(w3, 4, 5, 6, 7)
	w3 ^= w4 ^ 6; w4 = c.h(w4, 0, 1, 2, 3)
	w4 ^= w1 ^ 5; w1 = c.h(w1, 6, 7, 8, 9)
	w1 ^= w2 ^ 4; w2 = c.h(w2, 2, 3, 4, 5)
	w2 ^= w3 ^ 3; w3 = c.h(w3, 8, 9, 0, 1)
	w3 ^= w4 ^ 2; w4 = c.h(w4, 4, 5, 6, 7)
	w4 ^= w1 ^ 1; w1 = c.h(w1, 0, 1, 2, 3)

	binary.LittleEndian.PutUint16(dst[0:2], w4)
	binary.LittleEndian.PutUint16(dst[2:4], w3)
	binary.LittleEndian.PutUint16(dst[4:6], w2)
	binary.LittleEndian.PutUint16(dst[6:8], w1)
}
