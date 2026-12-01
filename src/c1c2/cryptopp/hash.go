package cryptopp

import (
	"crypto/md5"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"math/bits"
)

func SumMD5(data []byte) []byte {
	s := md5.Sum(data)
	return s[:]
}

func SumSHA256(data []byte) []byte {
	s := sha256.Sum256(data)
	return s[:]
}

func SumSHA384(data []byte) []byte {
	s := sha512.Sum384(data)
	return s[:]
}

func SumSHA512(data []byte) []byte {
	s := sha512.Sum512(data)
	return s[:]
}

// SumMD4 implements RFC 1320 MD4.
func SumMD4(data []byte) []byte {
	state := [4]uint32{0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476}
	rmdPadAndProcess(data, func(x *[16]uint32) {
		a, b, c, d := state[0], state[1], state[2], state[3]

		// Round 1
		s1 := [4]int{3, 7, 11, 19}
		for i := 0; i < 16; i++ {
			f := (b & c) | (^b & d)
			t := bits.RotateLeft32(a+f+x[i], s1[i&3])
			a, b, c, d = d, t, b, c
		}
		// Round 2
		s2 := [4]int{3, 5, 9, 13}
		r2 := [16]int{0, 4, 8, 12, 1, 5, 9, 13, 2, 6, 10, 14, 3, 7, 11, 15}
		for i := 0; i < 16; i++ {
			g := (b & c) | (b & d) | (c & d)
			t := bits.RotateLeft32(a+g+x[r2[i]]+0x5a827999, s2[i&3])
			a, b, c, d = d, t, b, c
		}
		// Round 3
		s3 := [4]int{3, 9, 11, 15}
		r3 := [16]int{0, 8, 4, 12, 2, 10, 6, 14, 1, 9, 5, 13, 3, 11, 7, 15}
		for i := 0; i < 16; i++ {
			h := b ^ c ^ d
			t := bits.RotateLeft32(a+h+x[r3[i]]+0x6ed9eba1, s3[i&3])
			a, b, c, d = d, t, b, c
		}

		state[0] += a
		state[1] += b
		state[2] += c
		state[3] += d
	})
	out := make([]byte, 16)
	for i, w := range state {
		binary.LittleEndian.PutUint32(out[i*4:], w)
	}
	return out
}

func SumRIPEMD160(data []byte) []byte {
	state := [5]uint32{0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476, 0xc3d2e1f0}
	rmdPadAndProcess(data, func(x *[16]uint32) {
		a1, b1, c1, d1, e1 := state[0], state[1], state[2], state[3], state[4]
		a2, b2, c2, d2, e2 := state[0], state[1], state[2], state[3], state[4]

		rmdRound5(&a1, &b1, &c1, &d1, &e1, x, rmdRL[0], rmdSL[0], rmdK0, rmdF)
		rmdRound5(&a1, &b1, &c1, &d1, &e1, x, rmdRL[1], rmdSL[1], rmdK1, rmdG)
		rmdRound5(&a1, &b1, &c1, &d1, &e1, x, rmdRL[2], rmdSL[2], rmdK2, rmdH)
		rmdRound5(&a1, &b1, &c1, &d1, &e1, x, rmdRL[3], rmdSL[3], rmdK3, rmdI)
		rmdRound5(&a1, &b1, &c1, &d1, &e1, x, rmdRL[4], rmdSL[4], rmdK4, rmdJ)

		rmdRound5(&a2, &b2, &c2, &d2, &e2, x, rmdRR[0], rmdSR[0], rmdK5, rmdJ)
		rmdRound5(&a2, &b2, &c2, &d2, &e2, x, rmdRR[1], rmdSR[1], rmdK6, rmdI)
		rmdRound5(&a2, &b2, &c2, &d2, &e2, x, rmdRR[2], rmdSR[2], rmdK7, rmdH)
		rmdRound5(&a2, &b2, &c2, &d2, &e2, x, rmdRR[3], rmdSR[3], rmdK8, rmdG)
		rmdRound5(&a2, &b2, &c2, &d2, &e2, x, rmdRR[4], rmdSR[4], rmdK9, rmdF)

		t := state[1] + c1 + d2
		state[1] = state[2] + d1 + e2
		state[2] = state[3] + e1 + a2
		state[3] = state[4] + a1 + b2
		state[4] = state[0] + b1 + c2
		state[0] = t
	})
	out := make([]byte, 20)
	for i, w := range state {
		binary.LittleEndian.PutUint32(out[i*4:], w)
	}
	return out
}

// RIPEMD-128 / RIPEMD-256 / RIPEMD-320 matching Crypto++ ripemd.cpp.

const (
	rmdK0 uint32 = 0
	rmdK1 uint32 = 0x5a827999
	rmdK2 uint32 = 0x6ed9eba1
	rmdK3 uint32 = 0x8f1bbcdc
	rmdK4 uint32 = 0xa953fd4e
	rmdK5 uint32 = 0x50a28be6
	rmdK6 uint32 = 0x5c4dd124
	rmdK7 uint32 = 0x6d703ef3
	rmdK8 uint32 = 0x7a6d76e9
	rmdK9 uint32 = 0
)

func rmdF(x, y, z uint32) uint32 { return x ^ y ^ z }
func rmdG(x, y, z uint32) uint32 { return z ^ (x & (y ^ z)) }
func rmdH(x, y, z uint32) uint32 { return z ^ (x | ^y) }
func rmdI(x, y, z uint32) uint32 { return y ^ (z & (x ^ y)) }
func rmdJ(x, y, z uint32) uint32 { return x ^ (y | ^z) }

func rmdPadAndProcess(data []byte, transform func(x *[16]uint32)) {
	var block [64]byte
	var x [16]uint32
	bitLen := uint64(len(data)) * 8

	for len(data) >= 64 {
		for i := 0; i < 16; i++ {
			x[i] = binary.LittleEndian.Uint32(data[i*4:])
		}
		transform(&x)
		data = data[64:]
	}

	n := copy(block[:], data)
	block[n] = 0x80
	n++
	if n > 56 {
		for i := n; i < 64; i++ {
			block[i] = 0
		}
		for i := 0; i < 16; i++ {
			x[i] = binary.LittleEndian.Uint32(block[i*4:])
		}
		transform(&x)
		n = 0
	}
	for i := n; i < 56; i++ {
		block[i] = 0
	}
	binary.LittleEndian.PutUint64(block[56:], bitLen)
	for i := 0; i < 16; i++ {
		x[i] = binary.LittleEndian.Uint32(block[i*4:])
	}
	transform(&x)
}

var (
	rmdRL = [5][16]int{
		{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
		{7, 4, 13, 1, 10, 6, 15, 3, 12, 0, 9, 5, 2, 14, 11, 8},
		{3, 10, 14, 4, 9, 15, 8, 1, 2, 7, 0, 6, 13, 11, 5, 12},
		{1, 9, 11, 10, 0, 8, 12, 4, 13, 3, 7, 15, 14, 5, 6, 2},
		{4, 0, 5, 9, 7, 12, 2, 10, 14, 1, 3, 8, 11, 6, 15, 13},
	}
	rmdRR = [5][16]int{
		{5, 14, 7, 0, 9, 2, 11, 4, 13, 6, 15, 8, 1, 10, 3, 12},
		{6, 11, 3, 7, 0, 13, 5, 10, 14, 15, 8, 12, 4, 9, 1, 2},
		{15, 5, 1, 3, 7, 14, 6, 9, 11, 8, 12, 2, 10, 0, 4, 13},
		{8, 6, 4, 1, 3, 11, 15, 0, 5, 12, 2, 13, 9, 7, 10, 14},
		{12, 15, 10, 4, 1, 5, 8, 7, 6, 2, 13, 14, 0, 3, 9, 11},
	}
	rmdSL = [5][16]int{
		{11, 14, 15, 12, 5, 8, 7, 9, 11, 13, 14, 15, 6, 7, 9, 8},
		{7, 6, 8, 13, 11, 9, 7, 15, 7, 12, 15, 9, 11, 7, 13, 12},
		{11, 13, 6, 7, 14, 9, 13, 15, 14, 8, 13, 6, 5, 12, 7, 5},
		{11, 12, 14, 15, 14, 15, 9, 8, 9, 14, 5, 6, 8, 6, 5, 12},
		{9, 15, 5, 11, 6, 8, 13, 12, 5, 12, 13, 14, 11, 8, 5, 6},
	}
	rmdSR = [5][16]int{
		{8, 9, 9, 11, 13, 15, 15, 5, 7, 7, 8, 11, 14, 14, 12, 6},
		{9, 13, 15, 7, 12, 8, 9, 11, 7, 7, 12, 7, 6, 15, 13, 11},
		{9, 7, 15, 11, 8, 6, 6, 14, 12, 13, 5, 14, 13, 13, 7, 5},
		{15, 5, 8, 11, 14, 14, 6, 14, 6, 9, 12, 9, 12, 5, 15, 8},
		{8, 5, 12, 9, 12, 5, 14, 6, 8, 13, 6, 5, 15, 13, 11, 11},
	}
)

func rmdRound4(a, b, c, d *uint32, x *[16]uint32, r, s [16]int, k uint32, f func(uint32, uint32, uint32) uint32) {
	aa, bb, cc, dd := *a, *b, *c, *d
	for i := 0; i < 16; i++ {
		switch i & 3 {
		case 0:
			aa = bits.RotateLeft32(aa+f(bb, cc, dd)+x[r[i]]+k, s[i])
		case 1:
			dd = bits.RotateLeft32(dd+f(aa, bb, cc)+x[r[i]]+k, s[i])
		case 2:
			cc = bits.RotateLeft32(cc+f(dd, aa, bb)+x[r[i]]+k, s[i])
		case 3:
			bb = bits.RotateLeft32(bb+f(cc, dd, aa)+x[r[i]]+k, s[i])
		}
	}
	*a, *b, *c, *d = aa, bb, cc, dd
}

func rmdRound5(a, b, c, d, e *uint32, x *[16]uint32, r, s [16]int, k uint32, f func(uint32, uint32, uint32) uint32) {
	aa, bb, cc, dd, ee := *a, *b, *c, *d, *e
	for i := 0; i < 16; i++ {
		t := bits.RotateLeft32(aa+f(bb, cc, dd)+x[r[i]]+k, s[i]) + ee
		aa = ee
		ee = dd
		dd = bits.RotateLeft32(cc, 10)
		cc = bb
		bb = t
	}
	// Note: 16 rotations of 5 registers shifts by 16 % 5 = 1, matching Crypto++'s unrolled Subround sequence.
	*a, *b, *c, *d, *e = aa, bb, cc, dd, ee
}

func SumRIPEMD128(data []byte) []byte {
	state := [4]uint32{0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476}
	rmdPadAndProcess(data, func(x *[16]uint32) {
		a1, b1, c1, d1 := state[0], state[1], state[2], state[3]
		a2, b2, c2, d2 := state[0], state[1], state[2], state[3]

		rmdRound4(&a1, &b1, &c1, &d1, x, rmdRL[0], rmdSL[0], rmdK0, rmdF)
		rmdRound4(&a1, &b1, &c1, &d1, x, rmdRL[1], rmdSL[1], rmdK1, rmdG)
		rmdRound4(&a1, &b1, &c1, &d1, x, rmdRL[2], rmdSL[2], rmdK2, rmdH)
		rmdRound4(&a1, &b1, &c1, &d1, x, rmdRL[3], rmdSL[3], rmdK3, rmdI)

		rmdRound4(&a2, &b2, &c2, &d2, x, rmdRR[0], rmdSR[0], rmdK5, rmdI)
		rmdRound4(&a2, &b2, &c2, &d2, x, rmdRR[1], rmdSR[1], rmdK6, rmdH)
		rmdRound4(&a2, &b2, &c2, &d2, x, rmdRR[2], rmdSR[2], rmdK7, rmdG)
		rmdRound4(&a2, &b2, &c2, &d2, x, rmdRR[3], rmdSR[3], rmdK9, rmdF)

		t := state[1] + c1 + d2
		state[1] = state[2] + d1 + a2
		state[2] = state[3] + a1 + b2
		state[3] = state[0] + b1 + c2
		state[0] = t
	})
	out := make([]byte, 16)
	for i, w := range state {
		binary.LittleEndian.PutUint32(out[i*4:], w)
	}
	return out
}

func SumRIPEMD256(data []byte) []byte {
	state := [8]uint32{
		0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476,
		0x76543210, 0xfedcba98, 0x89abcdef, 0x01234567,
	}
	rmdPadAndProcess(data, func(x *[16]uint32) {
		a1, b1, c1, d1 := state[0], state[1], state[2], state[3]
		a2, b2, c2, d2 := state[4], state[5], state[6], state[7]

		rmdRound4(&a1, &b1, &c1, &d1, x, rmdRL[0], rmdSL[0], rmdK0, rmdF)
		rmdRound4(&a2, &b2, &c2, &d2, x, rmdRR[0], rmdSR[0], rmdK5, rmdI)
		a1, a2 = a2, a1

		rmdRound4(&a1, &b1, &c1, &d1, x, rmdRL[1], rmdSL[1], rmdK1, rmdG)
		rmdRound4(&a2, &b2, &c2, &d2, x, rmdRR[1], rmdSR[1], rmdK6, rmdH)
		b1, b2 = b2, b1

		rmdRound4(&a1, &b1, &c1, &d1, x, rmdRL[2], rmdSL[2], rmdK2, rmdH)
		rmdRound4(&a2, &b2, &c2, &d2, x, rmdRR[2], rmdSR[2], rmdK7, rmdG)
		c1, c2 = c2, c1

		rmdRound4(&a1, &b1, &c1, &d1, x, rmdRL[3], rmdSL[3], rmdK3, rmdI)
		rmdRound4(&a2, &b2, &c2, &d2, x, rmdRR[3], rmdSR[3], rmdK9, rmdF)
		d1, d2 = d2, d1

		state[0] += a1
		state[1] += b1
		state[2] += c1
		state[3] += d1
		state[4] += a2
		state[5] += b2
		state[6] += c2
		state[7] += d2
	})
	out := make([]byte, 32)
	for i, w := range state {
		binary.LittleEndian.PutUint32(out[i*4:], w)
	}
	return out
}

func SumRIPEMD320(data []byte) []byte {
	state := [10]uint32{
		0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476, 0xc3d2e1f0,
		0x76543210, 0xfedcba98, 0x89abcdef, 0x01234567, 0x3c2d1e0f,
	}
	rmdPadAndProcess(data, func(x *[16]uint32) {
		a1, b1, c1, d1, e1 := state[0], state[1], state[2], state[3], state[4]
		a2, b2, c2, d2, e2 := state[5], state[6], state[7], state[8], state[9]

		// Round 0: F / J, then swap a1 <-> a2
		rmdRound5(&a1, &b1, &c1, &d1, &e1, x, rmdRL[0], rmdSL[0], rmdK0, rmdF)
		rmdRound5(&a2, &b2, &c2, &d2, &e2, x, rmdRR[0], rmdSR[0], rmdK5, rmdJ)
		// After rmdRound5: (a1,b1,c1,d1,e1) rotated right by 1 -> original e1 is now in a1?
		// Wait: let's keep exact register mapping!
		// In rmdRound5, before step 0: (a,b,c,d,e).
		// Step 0 modifies a (writes to b), rotates: new (a,b,c,d,e) = (e, a', b, rol10(c), d).
		// After 16 steps (16 % 5 == 1): (e_final, a_final, b_final, c_final, d_final)!
		// So the register that Crypto++ calls a1 is in b1, b1 is in c1, c1 is in d1, d1 is in e1, e1 is in a1!
		// Let's swap the exact Crypto++ registers:
		b1, b2 = b2, b1

		// Round 1: starts with Crypto++ (e1, a1, b1, c1, d1) which is ALREADY our (a1, b1, c1, d1, e1)!
		rmdRound5(&a1, &b1, &c1, &d1, &e1, x, rmdRL[1], rmdSL[1], rmdK1, rmdG)
		rmdRound5(&a2, &b2, &c2, &d2, &e2, x, rmdRR[1], rmdSR[1], rmdK6, rmdI)
		// Now rotated by 2 total: (d_final, e_final, a_final, b_final, c_final); Crypto++ b1 is in d1!
		d1, d2 = d2, d1

		// Round 2: starts with Crypto++ (d1, e1, a1, b1, c1) which is ALREADY our (a1, b1, c1, d1, e1)!
		rmdRound5(&a1, &b1, &c1, &d1, &e1, x, rmdRL[2], rmdSL[2], rmdK2, rmdH)
		rmdRound5(&a2, &b2, &c2, &d2, &e2, x, rmdRR[2], rmdSR[2], rmdK7, rmdH)
		// Now rotated by 3 total: (c_final, d_final, e_final, a_final, b_final); Crypto++ c1 is in a1!
		a1, a2 = a2, a1

		// Round 3: starts with Crypto++ (c1, d1, e1, a1, b1) which is ALREADY our (a1, b1, c1, d1, e1)!
		rmdRound5(&a1, &b1, &c1, &d1, &e1, x, rmdRL[3], rmdSL[3], rmdK3, rmdI)
		rmdRound5(&a2, &b2, &c2, &d2, &e2, x, rmdRR[3], rmdSR[3], rmdK8, rmdG)
		// Now rotated by 4 total: (b_final, c_final, d_final, e_final, a_final); Crypto++ d1 is in c1!
		c1, c2 = c2, c1

		// Round 4: starts with Crypto++ (b1, c1, d1, e1, a1) which is ALREADY our (a1, b1, c1, d1, e1)!
		rmdRound5(&a1, &b1, &c1, &d1, &e1, x, rmdRL[4], rmdSL[4], rmdK4, rmdJ)
		rmdRound5(&a2, &b2, &c2, &d2, &e2, x, rmdRR[4], rmdSR[4], rmdK9, rmdF)
		// Now rotated by 5 total (0 mod 5): (a_final, b_final, c_final, d_final, e_final)!
		e1, e2 = e2, e1

		state[0] += a1
		state[1] += b1
		state[2] += c1
		state[3] += d1
		state[4] += e1
		state[5] += a2
		state[6] += b2
		state[7] += c2
		state[8] += d2
		state[9] += e2
	})
	out := make([]byte, 40)
	for i, w := range state {
		binary.LittleEndian.PutUint32(out[i*4:], w)
	}
	return out
}
