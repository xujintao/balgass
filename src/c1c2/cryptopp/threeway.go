package cryptopp

import (
	"crypto/cipher"
	"encoding/binary"
	"errors"
	"math/bits"
)

const (
	threeWayRounds = 11
	threeWayStartE = 0x0b0b
	threeWayStartD = 0xb1b1
)

type threeWayCipher struct {
	ke [3]uint32
	kd [3]uint32
}

func NewThreeWay(key []byte) (cipher.Block, error) {
	if len(key) < 12 {
		return nil, errors.New("cryptopp: invalid ThreeWay key length")
	}
	c := &threeWayCipher{}
	for i := 0; i < 3; i++ {
		c.ke[i] = binary.BigEndian.Uint32(key[4*i:])
	}
	k0, k1, k2 := c.ke[0], c.ke[1], c.ke[2]
	threeWayTheta(&k0, &k1, &k2)
	threeWayMu(&k0, &k1, &k2)
	c.kd[0] = bits.ReverseBytes32(k0)
	c.kd[1] = bits.ReverseBytes32(k1)
	c.kd[2] = bits.ReverseBytes32(k2)
	return c, nil
}

func (c *threeWayCipher) BlockSize() int { return 12 }

func threeWayReverseBits(a uint32) uint32 {
	a = ((a & 0xAAAAAAAA) >> 1) | ((a & 0x55555555) << 1)
	a = ((a & 0xCCCCCCCC) >> 2) | ((a & 0x33333333) << 2)
	return ((a & 0xF0F0F0F0) >> 4) | ((a & 0x0F0F0F0F) << 4)
}

func threeWayMu(a0, a1, a2 *uint32) {
	*a1 = threeWayReverseBits(*a1)
	t := threeWayReverseBits(*a0)
	*a0 = threeWayReverseBits(*a2)
	*a2 = t
}

func threeWayPiGammaPi(a0, a1, a2 *uint32) {
	b2 := bits.RotateLeft32(*a2, 1)
	b0 := bits.RotateLeft32(*a0, 22)
	*a0 = bits.RotateLeft32(b0^(*a1|^b2), 1)
	*a2 = bits.RotateLeft32(b2^(b0|^*a1), 22)
	*a1 ^= b2 | ^b0
}

func threeWayTheta(a0, a1, a2 *uint32) {
	x0, x1, x2 := *a0, *a1, *a2
	c := x0 ^ x1 ^ x2
	c = bits.RotateLeft32(c, 16) ^ bits.RotateLeft32(c, 8)
	b0 := (x0 << 24) ^ (x2 >> 8) ^ (x1 << 8) ^ (x0 >> 24)
	b1 := (x1 << 24) ^ (x0 >> 8) ^ (x2 << 8) ^ (x1 >> 24)
	*a0 = x0 ^ c ^ b0
	*a1 = x1 ^ c ^ b1
	*a2 = x2 ^ c ^ (b0 >> 16) ^ (b1 << 16)
}

func (c *threeWayCipher) Encrypt(dst, src []byte) {
	a0 := binary.BigEndian.Uint32(src[0:4])
	a1 := binary.BigEndian.Uint32(src[4:8])
	a2 := binary.BigEndian.Uint32(src[8:12])

	rc := uint32(threeWayStartE)
	for i := 0; i < threeWayRounds; i++ {
		a0 ^= c.ke[0] ^ (rc << 16)
		a1 ^= c.ke[1]
		a2 ^= c.ke[2] ^ rc
		threeWayTheta(&a0, &a1, &a2)
		threeWayPiGammaPi(&a0, &a1, &a2)
		rc <<= 1
		if rc&0x10000 != 0 {
			rc ^= 0x11011
		}
	}
	a0 ^= c.ke[0] ^ (rc << 16)
	a1 ^= c.ke[1]
	a2 ^= c.ke[2] ^ rc
	threeWayTheta(&a0, &a1, &a2)

	binary.BigEndian.PutUint32(dst[0:4], a0)
	binary.BigEndian.PutUint32(dst[4:8], a1)
	binary.BigEndian.PutUint32(dst[8:12], a2)
}

func (c *threeWayCipher) Decrypt(dst, src []byte) {
	a0 := binary.LittleEndian.Uint32(src[0:4])
	a1 := binary.LittleEndian.Uint32(src[4:8])
	a2 := binary.LittleEndian.Uint32(src[8:12])

	rc := uint32(threeWayStartD)
	threeWayMu(&a0, &a1, &a2)
	for i := 0; i < threeWayRounds; i++ {
		a0 ^= c.kd[0] ^ (rc << 16)
		a1 ^= c.kd[1]
		a2 ^= c.kd[2] ^ rc
		threeWayTheta(&a0, &a1, &a2)
		threeWayPiGammaPi(&a0, &a1, &a2)
		rc <<= 1
		if rc&0x10000 != 0 {
			rc ^= 0x11011
		}
	}
	a0 ^= c.kd[0] ^ (rc << 16)
	a1 ^= c.kd[1]
	a2 ^= c.kd[2] ^ rc
	threeWayTheta(&a0, &a1, &a2)
	threeWayMu(&a0, &a1, &a2)

	binary.LittleEndian.PutUint32(dst[0:4], a0)
	binary.LittleEndian.PutUint32(dst[4:8], a1)
	binary.LittleEndian.PutUint32(dst[8:12], a2)
}
