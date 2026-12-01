package cryptopp

import (
	"bufio"
	"bytes"
	"crypto/cipher"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	s = strings.ReplaceAll(s, " ", "")
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatalf("invalid hex %q: %v", s, err)
	}
	return b
}

func checkBlockCipher(t *testing.T, name string, b cipher.Block, plain, want []byte) {
	t.Helper()
	bs := b.BlockSize()
	if len(plain) != bs || len(want) != bs {
		t.Fatalf("%s: block size mismatch: bs=%d plain=%d want=%d", name, bs, len(plain), len(want))
	}
	got := make([]byte, bs)
	b.Encrypt(got, plain)
	if !bytes.Equal(got, want) {
		t.Fatalf("%s Encrypt mismatch:\n plain=%x\n   got=%x\n  want=%x", name, plain, got, want)
	}
	dec := make([]byte, bs)
	b.Decrypt(dec, want)
	if !bytes.Equal(dec, plain) {
		t.Fatalf("%s Decrypt mismatch:\n cipher=%x\n    got=%x\n   want=%x", name, want, dec, plain)
	}
}

func TestHashesKAT(t *testing.T) {
	cases := []struct {
		name string
		fn   func([]byte) []byte
		in   string
		want string
	}{
		{"MD5-empty", SumMD5, "", "d41d8cd98f00b204e9800998ecf8427e"},
		{"MD5-abc", SumMD5, "abc", "900150983cd24fb0d6963f7d28e17f72"},
		{"MD4-empty", SumMD4, "", "31d6cfe0d16ae931b73c59d7e0c089c0"},
		{"MD4-abc", SumMD4, "abc", "a448017aaf21d8525fc10ae87aa6729d"},
		{"SHA256-abc", SumSHA256, "abc", "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"},
		{"SHA384-abc", SumSHA384, "abc", "cb00753f45a35e8bb5a03d699ac65007272c32ab0eded1631a8b605a43ff5bed8086072ba1e7cc2358baeca134c825a7"},
		{"SHA512-abc", SumSHA512, "abc", "ddaf35a193617abacc417349ae20413112e6fa4e89a97ea20a9eeee64b55d39a2192992a274fc1a836ba3c23a3feebbd454d4423643ce80e2a9ac94fa54ca49f"},
		{"RIPEMD160-empty", SumRIPEMD160, "", "9c1185a5c5e9fc54612808977ee8f548b2258d31"},
		{"RIPEMD160-abc", SumRIPEMD160, "abc", "8eb208f7e05d987a9b044a8e98c6b087f15a0bfc"},
		// RIPEMD-128 official test vectors (Dobbertin, Bosselaers, Preneel)
		{"RIPEMD128-empty", SumRIPEMD128, "", "cdf26213a150dc3ecb610f18f6b38b46"},
		{"RIPEMD128-a", SumRIPEMD128, "a", "86be7afa339d0fc7cfc785e72f578d33"},
		{"RIPEMD128-abc", SumRIPEMD128, "abc", "c14a12199c66e4ba84636b0f69144c77"},
		{"RIPEMD128-md", SumRIPEMD128, "message digest", "9e327b3d6e523062afc1132d7df9d1b8"},
		{"RIPEMD128-az", SumRIPEMD128, "abcdefghijklmnopqrstuvwxyz", "fd2aa607f71dc8f510714922b371834e"},
		{"RIPEMD128-long", SumRIPEMD128, "abcdbcdecdefdefgefghfghighijhijkijkljklmklmnlmnomnopnopq", "a1aa0689d0fafa2ddc22e88b49133a06"},
		// RIPEMD-256 official test vectors
		{"RIPEMD256-empty", SumRIPEMD256, "", "02ba4c4e5f8ecd1877fc52d64d30e37a2d9774fb1e5d026380ae0168e3c5522d"},
		{"RIPEMD256-a", SumRIPEMD256, "a", "f9333e45d857f5d90a91bab70a1eba0cfb1be4b0783c9acfcd883a9134692925"},
		{"RIPEMD256-abc", SumRIPEMD256, "abc", "afbd6e228b9d8cbbcef5ca2d03e6dba10ac0bc7dcbe4680e1e42d2e975459b65"},
		{"RIPEMD256-md", SumRIPEMD256, "message digest", "87e971759a1ce47a514d5c914c392c9018c7c46bc14465554afcdf54a5070c0e"},
		{"RIPEMD256-az", SumRIPEMD256, "abcdefghijklmnopqrstuvwxyz", "649d3034751ea216776bf9a18acc81bc7896118a5197968782dd1fd97d8d5133"},
		{"RIPEMD256-long", SumRIPEMD256, "abcdbcdecdefdefgefghfghighijhijkijkljklmklmnlmnomnopnopq", "3843045583aac6c8c8d9128573e7a9809afb2a0f34ccc36ea9e72f16f6368e3f"},
		// RIPEMD-320 official test vectors
		{"RIPEMD320-empty", SumRIPEMD320, "", "22d65d5661536cdc75c1fdf5c6de7b41b9f27325ebc61e8557177d705a0ec880151c3a32a00899b8"},
		{"RIPEMD320-a", SumRIPEMD320, "a", "ce78850638f92658a5a585097579926dda667a5716562cfcf6fbe77f63542f99b04705d6970dff5d"},
		{"RIPEMD320-abc", SumRIPEMD320, "abc", "de4c01b3054f8930a79d09ae738e92301e5a17085beffdc1b8d116713e74f82fa942d64cdbc4682d"},
		{"RIPEMD320-md", SumRIPEMD320, "message digest", "3a8e28502ed45d422f68844f9dd316e7b98533fa3f2a91d29f84d425c88d6b4eff727df66a7c0197"},
		{"RIPEMD320-az", SumRIPEMD320, "abcdefghijklmnopqrstuvwxyz", "cabdb1810b92470a2093aa6bce05952c28348cf43ff60841975166bb40ed234004b8824463e6b009"},
		{"RIPEMD320-long", SumRIPEMD320, "abcdbcdecdefdefgefghfghighijhijkijkljklmklmnlmnomnopnopq", "d034a7950cf722021ba4b84df769a5de2060e259df4c9bb4a4268c0e935bbc7470a969c9d072a1ac"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.fn([]byte(tc.in))
			want := mustHex(t, tc.want)
			if !bytes.Equal(got, want) {
				t.Fatalf("got %x, want %x", got, want)
			}
		})
	}
}

func readTriplets(t *testing.T, file string) [][3][]byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", file))
	if err != nil {
		t.Fatalf("read %s: %v", file, err)
	}
	fields := strings.Fields(string(data))
	if len(fields)%3 != 0 {
		t.Fatalf("%s: expected multiple of 3 fields, got %d", file, len(fields))
	}
	var out [][3][]byte
	for i := 0; i < len(fields); i += 3 {
		out = append(out, [3][]byte{
			mustHex(t, fields[i]),
			mustHex(t, fields[i+1]),
			mustHex(t, fields[i+2]),
		})
	}
	return out
}

func TestThreeWayKAT(t *testing.T) {
	for _, v := range readTriplets(t, "3wayval.dat") {
		c, err := NewThreeWay(v[0])
		if err != nil {
			t.Fatal(err)
		}
		checkBlockCipher(t, "ThreeWay", c, v[1], v[2])
	}
}

func TestGOSTKAT(t *testing.T) {
	for _, v := range readTriplets(t, "gostval.dat") {
		c, err := NewGOST(v[0])
		if err != nil {
			t.Fatal(err)
		}
		checkBlockCipher(t, "GOST", c, v[1], v[2])
	}
}

func TestIDEAKAT(t *testing.T) {
	for _, v := range readTriplets(t, "ideaval.dat") {
		c, err := NewIDEA(v[0])
		if err != nil {
			t.Fatal(err)
		}
		checkBlockCipher(t, "IDEA", c, v[1], v[2])
	}
}

func TestRC5KAT(t *testing.T) {
	// rc5val.dat uses RC5-32/12/16 (12 rounds).
	for _, v := range readTriplets(t, "rc5val.dat") {
		c, err := NewRC5Rounds(v[0], 12)
		if err != nil {
			t.Fatal(err)
		}
		checkBlockCipher(t, "RC5-12", c, v[1], v[2])
	}
	// Also verify default 16-round encrypt/decrypt round-trip.
	c, err := NewRC5(make([]byte, 16))
	if err != nil {
		t.Fatal(err)
	}
	plain := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	enc, dec := make([]byte, 8), make([]byte, 8)
	c.Encrypt(enc, plain)
	c.Decrypt(dec, enc)
	if !bytes.Equal(dec, plain) {
		t.Fatalf("RC5-16 roundtrip failed: got %x, want %x", dec, plain)
	}
}

func TestRC6KAT(t *testing.T) {
	for _, v := range readTriplets(t, "rc6val.dat") {
		c, err := NewRC6(v[0])
		if err != nil {
			t.Fatal(err)
		}
		checkBlockCipher(t, "RC6", c, v[1], v[2])
	}
}

func TestMARSKAT(t *testing.T) {
	for _, v := range readTriplets(t, "marsval.dat") {
		c, err := NewMARS(v[0])
		if err != nil {
			t.Fatal(err)
		}
		checkBlockCipher(t, "MARS", c, v[1], v[2])
	}
}

func TestSkipjackKAT(t *testing.T) {
	for _, v := range readTriplets(t, "skipjack.dat") {
		c, err := NewSkipjack(v[0])
		if err != nil {
			t.Fatal(err)
		}
		checkBlockCipher(t, "Skipjack", c, v[1], v[2])
	}
}

func TestSaferKAT(t *testing.T) {
	vecs := readTriplets(t, "saferval.dat")
	// Crypto++ saferval.dat layout:
	//   lines 0..3:   SAFER-K64   (8-byte key, 6 rounds)
	//   lines 4..7:   SAFER-K128  (16-byte key, 12 rounds)
	//   lines 8..11:  SAFER-SK64  (8-byte key, 6 rounds)
	//   lines 12..15: SAFER-SK128 (16-byte key, 10 rounds)
	rounds := []int{6, 6, 6, 6, 12, 12, 12, 12, 6, 6, 6, 6, 10, 10, 10, 10}
	for i, v := range vecs {
		strengthened := i >= 8
		c, err := newSafer(v[0], strengthened, rounds[i])
		if err != nil {
			t.Fatalf("line %d: %v", i, err)
		}
		checkBlockCipher(t, "SAFER", c, v[1], v[2])
	}
	// Verify default 16-byte key (10 rounds) round-trip for both K and SK.
	key := make([]byte, 16)
	plain := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	for _, fn := range []func([]byte) (cipher.Block, error){NewSaferK, NewSaferSK} {
		c, err := fn(key)
		if err != nil {
			t.Fatal(err)
		}
		enc, dec := make([]byte, 8), make([]byte, 8)
		c.Encrypt(enc, plain)
		c.Decrypt(dec, enc)
		if !bytes.Equal(dec, plain) {
			t.Fatalf("SAFER default roundtrip failed: got %x, want %x", dec, plain)
		}
	}
}

func TestTEAKAT(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "tea.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	var key, plain, ct []byte
	isTEA := false
	count := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch {
		case strings.HasPrefix(line, "Name:"):
			isTEA = strings.TrimSpace(strings.TrimPrefix(line, "Name:")) == "TEA/ECB"
		case strings.HasPrefix(line, "Key:"):
			key = mustHex(t, strings.TrimPrefix(line, "Key:"))
		case strings.HasPrefix(line, "Plaintext:"):
			plain = mustHex(t, strings.TrimPrefix(line, "Plaintext:"))
		case strings.HasPrefix(line, "Ciphertext:"):
			ct = mustHex(t, strings.TrimPrefix(line, "Ciphertext:"))
		case strings.HasPrefix(line, "Test:"):
			if !isTEA {
				continue
			}
			c, err := NewTEA(key)
			if err != nil {
				t.Fatal(err)
			}
			checkBlockCipher(t, "TEA", c, plain, ct)
			count++
		}
	}
	if count == 0 {
		t.Fatal("no TEA vectors tested")
	}
}

func TestCAST128AndTwofishAndDESKAT(t *testing.T) {
	// CAST-128 128-bit key vector from cast128v.dat
	c128, err := NewCAST128(mustHex(t, "0123456712345678234567893456789A"))
	if err != nil {
		t.Fatal(err)
	}
	checkBlockCipher(t, "CAST128", c128, mustHex(t, "0123456789ABCDEF"), mustHex(t, "238B4FE5847E44B2"))

	// Twofish 128-bit key vectors from twofishv.dat
	for _, v := range readTriplets(t, "twofishv.dat") {
		if len(v[0]) != 16 {
			continue
		}
		tf, err := NewTwofish(v[0])
		if err != nil {
			t.Fatal(err)
		}
		checkBlockCipher(t, "Twofish", tf, v[1], v[2])
	}

	// DES standard vector
	d1, err := NewDES(mustHex(t, "0123456789ABCDEF"))
	if err != nil {
		t.Fatal(err)
	}
	checkBlockCipher(t, "DES", d1, mustHex(t, "0123456789ABCDEF"), mustHex(t, "56CC09E7CFDC4CEF"))

	// DES-EDE2: E(K1, D(K2, E(K1, P))) verified against DES-EDE3 with K3=K1
	k1 := mustHex(t, "0123456789ABCDEF")
	k2 := mustHex(t, "23456789ABCDEF01")
	d2, err := NewDESEDE2(append(append([]byte{}, k1...), k2...))
	if err != nil {
		t.Fatal(err)
	}
	d3same, err := NewDESEDE3(append(append(append([]byte{}, k1...), k2...), k1...))
	if err != nil {
		t.Fatal(err)
	}
	p2 := mustHex(t, "4E6F772069732074")
	want2 := make([]byte, 8)
	d3same.Encrypt(want2, p2)
	checkBlockCipher(t, "DES-EDE2", d2, p2, want2)

	// DES-EDE3 standard vector ("The qufc" -> A826FD8CE53B855F)
	d3, err := NewDESEDE3(mustHex(t, "0123456789ABCDEF23456789ABCDEF01456789ABCDEF0123"))
	if err != nil {
		t.Fatal(err)
	}
	checkBlockCipher(t, "DES-EDE3", d3, mustHex(t, "5468652071756663"), mustHex(t, "A826FD8CE53B855F"))

	// DES-XEX3: Enc(P) = DES(k, P ^ x1) ^ x3
	x1 := mustHex(t, "0102030405060708")
	xk := mustHex(t, "0123456789ABCDEF")
	x3 := mustHex(t, "1112131415161718")
	xkey := append(append(append([]byte{}, x1...), xk...), x3...)
	dx, err := NewDESXEX3(xkey)
	if err != nil {
		t.Fatal(err)
	}
	p := make([]byte, 8)
	wantX := make([]byte, 8)
	desOut := mustHex(t, "56CC09E7CFDC4CEF")
	for i := 0; i < 8; i++ {
		p[i] = xk[i] ^ x1[i]
		wantX[i] = desOut[i] ^ x3[i]
	}
	checkBlockCipher(t, "DES-XEX3", dx, p, wantX)
}
