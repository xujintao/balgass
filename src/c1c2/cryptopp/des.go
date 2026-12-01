package cryptopp

import (
	"crypto/cipher"
	"crypto/des"
	"errors"
)

func NewDES(key []byte) (cipher.Block, error) {
	return des.NewCipher(key[:8])
}

func NewDESEDE2(key []byte) (cipher.Block, error) {
	if len(key) < 16 {
		return nil, errors.New("cryptopp: invalid DES-EDE2 key length")
	}
	var k [24]byte
	copy(k[0:16], key[:16])
	copy(k[16:24], key[:8])
	return des.NewTripleDESCipher(k[:])
}

func NewDESEDE3(key []byte) (cipher.Block, error) {
	if len(key) < 24 {
		return nil, errors.New("cryptopp: invalid DES-EDE3 key length")
	}
	return des.NewTripleDESCipher(key[:24])
}

type desXEX3 struct {
	des cipher.Block
	x1  [8]byte
	x3  [8]byte
}

// NewDESXEX3 implements Crypto++ DES_XEX3: key = x1(8) || desKey(8) || x3(8).
func NewDESXEX3(key []byte) (cipher.Block, error) {
	if len(key) < 24 {
		return nil, errors.New("cryptopp: invalid DES-XEX3 key length")
	}
	b, err := des.NewCipher(key[8:16])
	if err != nil {
		return nil, err
	}
	c := &desXEX3{des: b}
	copy(c.x1[:], key[0:8])
	copy(c.x3[:], key[16:24])
	return c, nil
}

func (c *desXEX3) BlockSize() int { return 8 }

func (c *desXEX3) Encrypt(dst, src []byte) {
	var tmp [8]byte
	for i := 0; i < 8; i++ {
		tmp[i] = src[i] ^ c.x1[i]
	}
	c.des.Encrypt(tmp[:], tmp[:])
	for i := 0; i < 8; i++ {
		dst[i] = tmp[i] ^ c.x3[i]
	}
}

func (c *desXEX3) Decrypt(dst, src []byte) {
	var tmp [8]byte
	for i := 0; i < 8; i++ {
		tmp[i] = src[i] ^ c.x3[i]
	}
	c.des.Decrypt(tmp[:], tmp[:])
	for i := 0; i < 8; i++ {
		dst[i] = tmp[i] ^ c.x1[i]
	}
}
