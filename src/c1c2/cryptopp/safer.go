package cryptopp

import (
	"crypto/cipher"
	"errors"
	"math/bits"
)

var saferExpTab = [256]byte{
	1, 45, 226, 147, 190, 69, 21, 174, 120, 3, 135, 164, 184, 56, 207, 63,
	8, 103, 9, 148, 235, 38, 168, 107, 189, 24, 52, 27, 187, 191, 114, 247,
	64, 53, 72, 156, 81, 47, 59, 85, 227, 192, 159, 216, 211, 243, 141, 177,
	255, 167, 62, 220, 134, 119, 215, 166, 17, 251, 244, 186, 146, 145, 100, 131,
	241, 51, 239, 218, 44, 181, 178, 43, 136, 209, 153, 203, 140, 132, 29, 20,
	129, 151, 113, 202, 95, 163, 139, 87, 60, 130, 196, 82, 92, 28, 232, 160,
	4, 180, 133, 74, 246, 19, 84, 182, 223, 12, 26, 142, 222, 224, 57, 252,
	32, 155, 36, 78, 169, 152, 158, 171, 242, 96, 208, 108, 234, 250, 199, 217,
	0, 212, 31, 110, 67, 188, 236, 83, 137, 254, 122, 93, 73, 201, 50, 194,
	249, 154, 248, 109, 22, 219, 89, 150, 68, 233, 205, 230, 70, 66, 143, 10,
	193, 204, 185, 101, 176, 210, 198, 172, 30, 65, 98, 41, 46, 14, 116, 80,
	2, 90, 195, 37, 123, 138, 42, 91, 240, 6, 13, 71, 111, 112, 157, 126,
	16, 206, 18, 39, 213, 76, 79, 214, 121, 48, 104, 54, 117, 125, 228, 237,
	128, 106, 144, 55, 162, 94, 118, 170, 197, 127, 61, 175, 165, 229, 25, 97,
	253, 77, 124, 183, 11, 238, 173, 75, 34, 245, 231, 115, 35, 33, 200, 5,
	225, 102, 221, 179, 88, 105, 99, 86, 15, 161, 49, 149, 23, 7, 58, 40,
}

var saferLogTab = [256]byte{
	128, 0, 176, 9, 96, 239, 185, 253, 16, 18, 159, 228, 105, 186, 173, 248,
	192, 56, 194, 101, 79, 6, 148, 252, 25, 222, 106, 27, 93, 78, 168, 130,
	112, 237, 232, 236, 114, 179, 21, 195, 255, 171, 182, 71, 68, 1, 172, 37,
	201, 250, 142, 65, 26, 33, 203, 211, 13, 110, 254, 38, 88, 218, 50, 15,
	32, 169, 157, 132, 152, 5, 156, 187, 34, 140, 99, 231, 197, 225, 115, 198,
	175, 36, 91, 135, 102, 39, 247, 87, 244, 150, 177, 183, 92, 139, 213, 84,
	121, 223, 170, 246, 62, 163, 241, 17, 202, 245, 209, 23, 123, 147, 131, 188,
	189, 82, 30, 235, 174, 204, 214, 53, 8, 200, 138, 180, 226, 205, 191, 217,
	208, 80, 89, 63, 77, 98, 52, 10, 72, 136, 181, 86, 76, 46, 107, 158,
	210, 61, 60, 3, 19, 251, 151, 81, 117, 74, 145, 113, 35, 190, 118, 42,
	95, 249, 212, 85, 11, 220, 55, 49, 22, 116, 215, 119, 167, 230, 7, 219,
	164, 47, 70, 243, 97, 69, 103, 227, 12, 162, 59, 28, 133, 24, 4, 29,
	41, 160, 143, 178, 90, 216, 166, 126, 238, 141, 83, 75, 161, 154, 193, 14,
	122, 73, 165, 44, 129, 196, 199, 54, 43, 127, 67, 149, 51, 242, 108, 104,
	109, 240, 2, 40, 206, 221, 155, 234, 94, 153, 124, 20, 134, 207, 229, 66,
	184, 64, 120, 45, 58, 233, 100, 31, 146, 144, 125, 57, 111, 224, 137, 48,
}

type saferCipher struct {
	keySchedule []byte
}

func NewSaferK(key []byte) (cipher.Block, error) {
	return newSafer(key, false, 0)
}

func NewSaferSK(key []byte) (cipher.Block, error) {
	return newSafer(key, true, 0)
}

func newSafer(key []byte, strengthened bool, rounds int) (cipher.Block, error) {
	if len(key) != 8 && len(key) != 16 {
		return nil, errors.New("cryptopp: invalid SAFER key length")
	}
	if rounds == 0 {
		if len(key) == 8 {
			if strengthened {
				rounds = 8
			} else {
				rounds = 6
			}
		} else {
			rounds = 10
		}
	}
	if rounds > 13 {
		rounds = 13
	}

	userkey2 := key
	if len(key) == 16 {
		userkey2 = key[8:]
	}

	ks := make([]byte, 1+8*(1+2*rounds))
	idx := 0
	ks[idx] = byte(rounds)
	idx++

	var ka, kb [9]byte
	for j := 0; j < 8; j++ {
		ka[j] = bits.RotateLeft8(key[j], 5)
		ka[8] ^= ka[j]
		kb[j] = userkey2[j]
		kb[8] ^= kb[j]
		ks[idx] = userkey2[j]
		idx++
	}

	for i := 1; i <= rounds; i++ {
		for j := 0; j < 9; j++ {
			ka[j] = bits.RotateLeft8(ka[j], 6)
			kb[j] = bits.RotateLeft8(kb[j], 6)
		}
		for j := 0; j < 8; j++ {
			var v byte
			if strengthened {
				v = ka[(j+2*i-1)%9]
			} else {
				v = ka[j]
			}
			ks[idx] = v + saferExpTab[saferExpTab[byte(18*i+j+1)]]
			idx++
		}
		for j := 0; j < 8; j++ {
			var v byte
			if strengthened {
				v = kb[(j+2*i)%9]
			} else {
				v = kb[j]
			}
			ks[idx] = v + saferExpTab[saferExpTab[byte(18*i+j+10)]]
			idx++
		}
	}

	return &saferCipher{keySchedule: ks}, nil
}

func (c *saferCipher) BlockSize() int { return 8 }

func saferPHT(x, y *byte) {
	*y += *x
	*x += *y
}

func saferIPHT(x, y *byte) {
	*x -= *y
	*y -= *x
}

func (c *saferCipher) Encrypt(dst, src []byte) {
	a, b, cc, d := src[0], src[1], src[2], src[3]
	e, f, g, h := src[4], src[5], src[6], src[7]
	rounds := int(c.keySchedule[0])
	key := c.keySchedule[1:]

	for r := 0; r < rounds; r++ {
		a ^= key[0]; b += key[1]; cc += key[2]; d ^= key[3]
		e ^= key[4]; f += key[5]; g += key[6]; h ^= key[7]
		a = saferExpTab[a] + key[8]; b = saferLogTab[b] ^ key[9]
		cc = saferLogTab[cc] ^ key[10]; d = saferExpTab[d] + key[11]
		e = saferExpTab[e] + key[12]; f = saferLogTab[f] ^ key[13]
		g = saferLogTab[g] ^ key[14]; h = saferExpTab[h] + key[15]
		key = key[16:]

		saferPHT(&a, &b); saferPHT(&cc, &d); saferPHT(&e, &f); saferPHT(&g, &h)
		saferPHT(&a, &cc); saferPHT(&e, &g); saferPHT(&b, &d); saferPHT(&f, &h)
		saferPHT(&a, &e); saferPHT(&b, &f); saferPHT(&cc, &g); saferPHT(&d, &h)
		b, e, cc = e, cc, b
		d, f, g = f, g, d
	}

	a ^= key[0]; b += key[1]; cc += key[2]; d ^= key[3]
	e ^= key[4]; f += key[5]; g += key[6]; h ^= key[7]

	dst[0], dst[1], dst[2], dst[3] = a, b, cc, d
	dst[4], dst[5], dst[6], dst[7] = e, f, g, h
}

func (c *saferCipher) Decrypt(dst, src []byte) {
	a, b, cc, d := src[0], src[1], src[2], src[3]
	e, f, g, h := src[4], src[5], src[6], src[7]
	rounds := int(c.keySchedule[0])
	off := 8*(1+2*rounds) - 7
	key := c.keySchedule[off:]

	h ^= key[7]; g -= key[6]; f -= key[5]; e ^= key[4]
	d ^= key[3]; cc -= key[2]; b -= key[1]; a ^= key[0]

	for r := 0; r < rounds; r++ {
		off -= 16
		key = c.keySchedule[off:]
		e, b, cc = b, cc, e
		f, d, g = d, g, f
		saferIPHT(&a, &e); saferIPHT(&b, &f); saferIPHT(&cc, &g); saferIPHT(&d, &h)
		saferIPHT(&a, &cc); saferIPHT(&e, &g); saferIPHT(&b, &d); saferIPHT(&f, &h)
		saferIPHT(&a, &b); saferIPHT(&cc, &d); saferIPHT(&e, &f); saferIPHT(&g, &h)

		h -= key[15]; g ^= key[14]; f ^= key[13]; e -= key[12]
		d -= key[11]; cc ^= key[10]; b ^= key[9]; a -= key[8]
		h = saferLogTab[h] ^ key[7]; g = saferExpTab[g] - key[6]
		f = saferExpTab[f] - key[5]; e = saferLogTab[e] ^ key[4]
		d = saferLogTab[d] ^ key[3]; cc = saferExpTab[cc] - key[2]
		b = saferExpTab[b] - key[1]; a = saferLogTab[a] ^ key[0]
	}

	dst[0], dst[1], dst[2], dst[3] = a, b, cc, d
	dst[4], dst[5], dst[6], dst[7] = e, f, g, h
}
