package twister

import (
	"bytes"
	"math/rand"
	"testing"
)

func TestAll93RulesRoundTrip(t *testing.T) {
	if len(packetTwisterSpecs) != 93 {
		t.Fatalf("expected 93 rules, got %d", len(packetTwisterSpecs))
	}
	rng := rand.New(rand.NewSource(12345))
	sizes := []int{0, 1, 3, 4, 7, 8, 15, 16, 31, 32, 64}

	for _, spec := range packetTwisterSpecs {
		for _, sz := range sizes {
			orig := make([]byte, sz)
			rng.Read(orig)
			buf := append([]byte(nil), orig...)
			Twist(spec.opcode, buf)
			if sz < 4 && !bytes.Equal(buf, orig) {
				t.Fatalf("opcode 0x%02X size %d modified payload < 4", spec.opcode, sz)
			}
			Untwist(spec.opcode, buf)
			if !bytes.Equal(buf, orig) {
				t.Fatalf("opcode 0x%02X size %d roundtrip failed", spec.opcode, sz)
			}
		}
	}

	// Unregistered opcode (0xF4 ConnectServer) must be a no-op.
	orig := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	buf := append([]byte(nil), orig...)
	Twist(0xF4, buf)
	if !bytes.Equal(buf, orig) {
		t.Fatal("unregistered opcode 0xF4 modified payload")
	}
}
