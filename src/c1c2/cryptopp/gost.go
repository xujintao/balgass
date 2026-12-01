package cryptopp

import (
	"crypto/cipher"
	"encoding/binary"
	"errors"
	"math/bits"
)

// Applied Cryptography 2nd Ed., p. 333 S-boxes used by Crypto++ GOST.
var gostSBox = [8][16]byte{
	{4, 10, 9, 2, 13, 8, 0, 14, 6, 11, 1, 12, 7, 15, 5, 3},
	{14, 11, 4, 12, 6, 13, 15, 10, 2, 3, 8, 1, 0, 7, 5, 9},
	{5, 8, 1, 13, 10, 3, 4, 2, 14, 15, 12, 7, 6, 0, 9, 11},
	{7, 13, 10, 1, 0, 8, 9, 15, 14, 4, 6, 12, 11, 2, 5, 3},
	{6, 12, 7, 1, 5, 15, 13, 8, 4, 10, 9, 14, 0, 3, 11, 2},
	{4, 11, 10, 0, 7, 2, 1, 13, 3, 6, 8, 5, 9, 12, 15, 14},
	{13, 11, 4, 1, 3, 15, 5, 9, 0, 10, 14, 7, 6, 8, 2, 12},
	{1, 15, 13, 0, 5, 7, 10, 4, 9, 2, 3, 14, 6, 11, 8, 12},
}

var gostSTable [4][256]uint32

func init() {
	for i := 0; i < 4; i++ {
		for j := 0; j < 256; j++ {
			temp := uint32(gostSBox[2*i][j%16]) | (uint32(gostSBox[2*i+1][j/16]) << 4)
			gostSTable[i][j] = bits.RotateLeft32(temp, 11+8*i)
		}
	}
}

func gostF(x uint32) uint32 {
	return gostSTable[3][byte(x>>24)] ^
		gostSTable[2][byte(x>>16)] ^
		gostSTable[1][byte(x>>8)] ^
		gostSTable[0][byte(x)]
}

type gostCipher struct {
	key [8]uint32
}

func NewGOST(key []byte) (cipher.Block, error) {
	if len(key) < 32 {
		return nil, errors.New("cryptopp: invalid GOST key length")
	}
	c := &gostCipher{}
	for i := 0; i < 8; i++ {
		c.key[i] = binary.LittleEndian.Uint32(key[4*i:])
	}
	return c, nil
}

func (c *gostCipher) BlockSize() int { return 8 }

func (c *gostCipher) Encrypt(dst, src []byte) {
	n1 := binary.LittleEndian.Uint32(src[0:4])
	n2 := binary.LittleEndian.Uint32(src[4:8])

	for i := 0; i < 3; i++ {
		n2 ^= gostF(n1 + c.key[0])
		n1 ^= gostF(n2 + c.key[1])
		n2 ^= gostF(n1 + c.key[2])
		n1 ^= gostF(n2 + c.key[3])
		n2 ^= gostF(n1 + c.key[4])
		n1 ^= gostF(n2 + c.key[5])
		n2 ^= gostF(n1 + c.key[6])
		n1 ^= gostF(n2 + c.key[7])
	}
	n2 ^= gostF(n1 + c.key[7])
	n1 ^= gostF(n2 + c.key[6])
	n2 ^= gostF(n1 + c.key[5])
	n1 ^= gostF(n2 + c.key[4])
	n2 ^= gostF(n1 + c.key[3])
	n1 ^= gostF(n2 + c.key[2])
	n2 ^= gostF(n1 + c.key[1])
	n1 ^= gostF(n2 + c.key[0])

	binary.LittleEndian.PutUint32(dst[0:4], n2)
	binary.LittleEndian.PutUint32(dst[4:8], n1)
}

func (c *gostCipher) Decrypt(dst, src []byte) {
	n1 := binary.LittleEndian.Uint32(src[0:4])
	n2 := binary.LittleEndian.Uint32(src[4:8])

	n2 ^= gostF(n1 + c.key[0])
	n1 ^= gostF(n2 + c.key[1])
	n2 ^= gostF(n1 + c.key[2])
	n1 ^= gostF(n2 + c.key[3])
	n2 ^= gostF(n1 + c.key[4])
	n1 ^= gostF(n2 + c.key[5])
	n2 ^= gostF(n1 + c.key[6])
	n1 ^= gostF(n2 + c.key[7])
	for i := 0; i < 3; i++ {
		n2 ^= gostF(n1 + c.key[7])
		n1 ^= gostF(n2 + c.key[6])
		n2 ^= gostF(n1 + c.key[5])
		n1 ^= gostF(n2 + c.key[4])
		n2 ^= gostF(n1 + c.key[3])
		n1 ^= gostF(n2 + c.key[2])
		n2 ^= gostF(n1 + c.key[1])
		n1 ^= gostF(n2 + c.key[0])
	}

	binary.LittleEndian.PutUint32(dst[0:4], n2)
	binary.LittleEndian.PutUint32(dst[4:8], n1)
}
