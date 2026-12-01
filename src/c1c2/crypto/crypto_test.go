package crypto

import (
	"bytes"
	"math/rand"
	"testing"
)

func TestState5000PacketsBothDirections(t *testing.T) {
	rng := rand.New(rand.NewSource(42))

	// C2S: client Encrypt -> server Decrypt
	clientEnc := NewState()
	serverDec := NewState()

	// S2C: server Encrypt -> client Decrypt
	serverEnc := NewState()
	clientDec := NewState()

	rekeys := 0
	for i := 0; i < 5000; i++ {
		n := 1 + rng.Intn(64)
		plain := make([]byte, n)
		rng.Read(plain)

		if clientEnc.counter == clientEnc.cipher.Limit() {
			rekeys++
		}

		enc, err := clientEnc.Encrypt(plain)
		if err != nil {
			t.Fatalf("C2S pkt %d encrypt: %v", i, err)
		}
		got, err := serverDec.Decrypt(enc)
		if err != nil {
			t.Fatalf("C2S pkt %d decrypt: %v", i, err)
		}
		if !bytes.Equal(got, plain) {
			t.Fatalf("C2S pkt %d mismatch", i)
		}

		// S2C
		enc2, err := serverEnc.Encrypt(plain)
		if err != nil {
			t.Fatalf("S2C pkt %d encrypt: %v", i, err)
		}
		got2, err := clientDec.Decrypt(enc2)
		if err != nil {
			t.Fatalf("S2C pkt %d decrypt: %v", i, err)
		}
		if !bytes.Equal(got2, plain) {
			t.Fatalf("S2C pkt %d mismatch", i)
		}
	}
	if rekeys < 2 {
		t.Fatalf("expected at least 2 rekeys over 5000 packets, got %d", rekeys)
	}
	t.Logf("verified 5000 packets in each direction across %d rekeys", rekeys)
}

func TestAllCipherSelections(t *testing.T) {
	var key [0x800]byte
	for i := range key {
		key[i] = byte(i*37 + 13)
	}
	plain := []byte("hello packet cipher test payload!")

	// Cases 0..8
	for sel := uint32(0); sel < 9; sel++ {
		var c Cipher
		c.selectCipher(sel, key[:])
		if c.Limit() != 0x800 {
			t.Fatalf("sel %d: limit=%d want 2048", sel, c.Limit())
		}
		enc, err := c.Encrypt(plain)
		if err != nil {
			t.Fatalf("sel %d encrypt: %v", sel, err)
		}
		dec, err := c.Decrypt(enc)
		if err != nil {
			t.Fatalf("sel %d decrypt: %v", sel, err)
		}
		if !bytes.Equal(dec, plain) {
			t.Fatalf("sel %d mismatch", sel)
		}
	}

	// Case 9 sub-cases 0..7
	wantLimits := [8]uint32{8, 8, 8, 32, 8, 32, 8, 32}
	for sub := byte(0); sub < 8; sub++ {
		key[0] = sub
		var c Cipher
		c.selectCipher(9, key[:])
		if c.Limit() != wantLimits[sub] {
			t.Fatalf("sel 9/%d: limit=%d want %d", sub, c.Limit(), wantLimits[sub])
		}
		enc, err := c.Encrypt(plain)
		if err != nil {
			t.Fatalf("sel 9/%d encrypt: %v", sub, err)
		}
		dec, err := c.Decrypt(enc)
		if err != nil {
			t.Fatalf("sel 9/%d decrypt: %v", sub, err)
		}
		if !bytes.Equal(dec, plain) {
			t.Fatalf("sel 9/%d mismatch", sub)
		}
	}
}

func TestAllHashBranches(t *testing.T) {
	// Exercise all 11 hash branches (0..10) with keys of length >= 10 and < 10.
	plain := []byte{0x00, 0xF1, 0x01, 0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF}
	for b := 0; b < 11; b++ {
		key := make([]byte, 32)
		key[0] = 0x10
		key[1] = 0x10 // key[0]^key[1] = 0
		key[2] = 0    // 0 % 3 = 0 -> cmp = 0
		key[3] = 0
		key[4] = byte(b) // selector = b
		var c Cipher
		c.Initialize(key)
		enc, err := c.Encrypt(plain)
		if err != nil {
			t.Fatalf("branch %d encrypt: %v", b, err)
		}
		dec, err := c.Decrypt(enc)
		if err != nil {
			t.Fatalf("branch %d decrypt: %v", b, err)
		}
		if !bytes.Equal(dec, plain) {
			t.Fatalf("branch %d mismatch", b)
		}
	}
	// Short key (< 10 bytes)
	var c Cipher
	c.Initialize([]byte{7, 1, 2})
	enc, err := c.Encrypt(plain)
	if err != nil {
		t.Fatal(err)
	}
	dec, err := c.Decrypt(enc)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(dec, plain) {
		t.Fatal("short key mismatch")
	}
}

func TestDecryptInvalidInputs(t *testing.T) {
	s := NewState()
	// Failed decrypt must not advance counter.
	if _, err := s.Decrypt(nil); err == nil {
		t.Fatal("expected error for nil")
	}
	if _, err := s.Decrypt([]byte{1, 2, 3}); err == nil {
		t.Fatal("expected error for bad length")
	}
	if s.counter != 1 {
		t.Fatalf("counter advanced on failed decrypt: %d", s.counter)
	}
}
