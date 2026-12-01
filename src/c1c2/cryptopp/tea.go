package cryptopp

import (
	"crypto/cipher"
	"encoding/binary"
	"errors"
)

const (
	teaDelta  uint32 = 0x9e3779b9
	teaRounds        = 32 // 64 Feistel rounds (Crypto++ default)
)

type teaCipher struct {
	k [4]uint32
}

// NewTEA implements Crypto++ TEA (16-byte key, 8-byte block, 32 cycles, big-endian).
func NewTEA(key []byte) (cipher.Block, error) {
	if len(key) < 16 {
		return nil, errors.New("cryptopp: invalid TEA key length")
	}
	return &teaCipher{
		k: [4]uint32{
			binary.BigEndian.Uint32(key[0:4]),
			binary.BigEndian.Uint32(key[4:8]),
			binary.BigEndian.Uint32(key[8:12]),
			binary.BigEndian.Uint32(key[12:16]),
		},
	}, nil
}

func (c *teaCipher) BlockSize() int { return 8 }

func (c *teaCipher) Encrypt(dst, src []byte) {
	v0 := binary.BigEndian.Uint32(src[0:4])
	v1 := binary.BigEndian.Uint32(src[4:8])
	var sum uint32
	for i := 0; i < teaRounds; i++ {
		sum += teaDelta
		v0 += ((v1 << 4) + c.k[0]) ^ (v1 + sum) ^ ((v1 >> 5) + c.k[1])
		v1 += ((v0 << 4) + c.k[2]) ^ (v0 + sum) ^ ((v0 >> 5) + c.k[3])
	}
	binary.BigEndian.PutUint32(dst[0:4], v0)
	binary.BigEndian.PutUint32(dst[4:8], v1)
}

func (c *teaCipher) Decrypt(dst, src []byte) {
	v0 := binary.BigEndian.Uint32(src[0:4])
	v1 := binary.BigEndian.Uint32(src[4:8])
	sum := uint32(0xc6ef3720) // (teaDelta * 32) mod 2^32
	for i := 0; i < teaRounds; i++ {
		v1 -= ((v0 << 4) + c.k[2]) ^ (v0 + sum) ^ ((v0 >> 5) + c.k[3])
		v0 -= ((v1 << 4) + c.k[0]) ^ (v1 + sum) ^ ((v1 >> 5) + c.k[1])
		sum -= teaDelta
	}
	binary.BigEndian.PutUint32(dst[0:4], v0)
	binary.BigEndian.PutUint32(dst[4:8], v1)
}
