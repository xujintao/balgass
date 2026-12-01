package twister

import "math/bits"

type opKind byte

const (
	opSwapBit opKind = iota
	opSwapByte
	opXorByte
	opRotL
)

type twistOp struct {
	kind opKind
	a    byte
	b    byte
	c    byte
}

type rule struct {
	id        int
	opcode    byte
	ctorAddr  uint32
	vtable    uint32
	twistVA   uint32
	untwistVA uint32
	tier4     []twistOp
	tier8     []twistOp
	tier16    []twistOp
	tier32    []twistOp
}

func twSwapBit(byteIdx, bitA, bitB byte) twistOp {
	return twistOp{kind: opSwapBit, a: byteIdx, b: bitA, c: bitB}
}
func twSwapByte(a, b byte) twistOp      { return twistOp{kind: opSwapByte, a: a, b: b} }
func twXorByte(byteIdx, mask byte) twistOp { return twistOp{kind: opXorByte, a: byteIdx, b: mask} }
func twRotL(byteIdx, shift byte) twistOp { return twistOp{kind: opRotL, a: byteIdx, b: shift} }

var byOpcode [256]*rule

func init() {
	for i := range packetTwisterSpecs {
		r := &packetTwisterSpecs[i]
		byOpcode[r.opcode] = r
	}
}

func (r *rule) selectTier(n int) []twistOp {
	switch {
	case n < 4:
		return nil
	case n < 8:
		return r.tier4
	case n < 16:
		return r.tier8
	case n < 32:
		return r.tier16
	default:
		return r.tier32
	}
}

// Twist applies the client's PacketTwister transformation in place.
func Twist(opcode byte, payload []byte) {
	r := byOpcode[opcode]
	if r == nil {
		return
	}
	ops := r.selectTier(len(payload))
	for _, op := range ops {
		switch op.kind {
		case opSwapBit:
			swapBit(payload, op.a, op.b, op.c)
		case opSwapByte:
			payload[op.a], payload[op.b] = payload[op.b], payload[op.a]
		case opXorByte:
			payload[op.a] ^= op.b
		case opRotL:
			payload[op.a] = bits.RotateLeft8(payload[op.a], int(op.b&7))
		}
	}
}

// Untwist reverses the client's PacketTwister transformation in place.
func Untwist(opcode byte, payload []byte) {
	r := byOpcode[opcode]
	if r == nil {
		return
	}
	ops := r.selectTier(len(payload))
	for i := len(ops) - 1; i >= 0; i-- {
		op := ops[i]
		switch op.kind {
		case opSwapBit:
			swapBit(payload, op.a, op.b, op.c)
		case opSwapByte:
			payload[op.a], payload[op.b] = payload[op.b], payload[op.a]
		case opXorByte:
			payload[op.a] ^= op.b
		case opRotL:
			payload[op.a] = bits.RotateLeft8(payload[op.a], int((8-op.b)&7))
		}
	}
}

func swapBit(payload []byte, byteIdx, bitA, bitB byte) {
	v := payload[byteIdx]
	if ((v >> bitA) & 1) != ((v >> bitB) & 1) {
		payload[byteIdx] = v ^ ((1 << bitA) | (1 << bitB))
	}
}
