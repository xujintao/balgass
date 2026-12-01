package crypto

import (
	"crypto/cipher"
	"errors"

	"github.com/xujintao/balgass/src/c1c2/cryptopp"
)

// InitialKey is the 32-byte ASCII key at 0x01186224 loaded by 0x00B99CB0
// and passed to CipherHandle::Initialize on every new connection (0x00B99A30).
var InitialKey = []byte("98135003732920532106543021784355")

const (
	keyMaterialSize = 0x80
	keyMaterialInit = 0x63
	maxPlainSize    = 0x1000
)

var (
	ErrCipherNotInit = errors.New("c1c2/crypto: cipher not initialized")
	ErrInvalidLength = errors.New("c1c2/crypto: invalid ciphertext length")
	ErrInvalidPad    = errors.New("c1c2/crypto: invalid padding or output length")
)

// State holds one direction's per-connection cipher state (ConnectionCipherState, 0x00B99A30).
type State struct {
	cipher      Cipher
	counter     uint32
	keyMaterial [keyMaterialSize]byte
}

// NewState initializes a per-connection cipher state with InitialKey.
func NewState() *State {
	s := &State{counter: 1}
	for i := range s.keyMaterial {
		s.keyMaterial[i] = keyMaterialInit
	}
	s.cipher.Initialize(InitialKey)
	return s
}

// Encrypt encrypts plain and advances the rolling rekey state (0x00B98ED0).
func (s *State) Encrypt(plain []byte) ([]byte, error) {
	enc, err := s.cipher.Encrypt(plain)
	if err != nil {
		return nil, err
	}
	s.advance(plain)
	return enc, nil
}

// Decrypt decrypts enc and, when output is non-empty, advances the rolling rekey state (0x00B98FC0).
func (s *State) Decrypt(enc []byte) ([]byte, error) {
	plain, err := s.cipher.Decrypt(enc)
	if err != nil {
		return nil, err
	}
	if len(plain) > 0 {
		s.advance(plain)
	}
	return plain, nil
}

func (s *State) advance(plain []byte) {
	s.recordInput(plain)
	if s.counter == s.cipher.Limit() {
		s.cipher.Initialize(s.keyMaterial[:])
		s.counter = 1
	} else {
		s.counter++
	}
}

func (s *State) recordInput(plain []byte) {
	if len(plain) == 0 {
		return
	}
	count := 1
	if len(plain) > 8 {
		count = 8
	}
	for i := 0; i < count; i++ {
		v := plain[i]
		s.keyMaterial[v&0x7F] = v
	}
}

// Cipher corresponds to client CipherHandle (0x00BA1B70 / 0x00BAA470 / 0x00BAA070).
type Cipher struct {
	block cipher.Block
	limit uint32
}

// Limit returns the packet count limit before rekeying (CipherHandle::GetLimit, 0x00BA1BD0).
func (c *Cipher) Limit() uint32 {
	return c.limit
}

// Initialize derives a digest via one of 11 hash branches and selects the active
// block cipher (CipherHandle::Initialize, 0x00BAA470).
func (c *Cipher) Initialize(key []byte) {
	var scratch [0x800]byte
	if len(key) == 0 {
		return
	}
	selector := key[0]
	if len(key) >= 10 {
		var cmp byte
		if uint32(key[0]^key[1]) < uint32(key[2])%3 {
			cmp = 1
		}
		selector = (cmp | key[3]) ^ key[4]
	}

	branch := uint32(selector) % 11
	var digest []byte
	var selectionOffset int
	switch branch {
	case 1:
		digest = cryptopp.SumSHA256(key)
		selectionOffset = 0
	case 0, 2, 6:
		digest = cryptopp.SumMD5(key)
		if branch == 6 {
			selectionOffset = 4
		} else {
			selectionOffset = 9
		}
	case 3:
		digest = cryptopp.SumSHA512(key)
		selectionOffset = 1
	case 4:
		digest = cryptopp.SumSHA384(key)
		selectionOffset = 2
	case 5:
		digest = cryptopp.SumMD4(key)
		selectionOffset = 3
	case 7:
		digest = cryptopp.SumRIPEMD160(key)
		selectionOffset = 5
	case 8:
		digest = cryptopp.SumRIPEMD320(key)
		selectionOffset = 6
	case 9:
		digest = cryptopp.SumRIPEMD128(key)
		selectionOffset = 7
	case 10:
		digest = cryptopp.SumRIPEMD256(key)
		selectionOffset = 8
	}
	copy(scratch[:], digest)
	c.selectCipher(uint32(scratch[selectionOffset])%10, scratch[:])
}

// selectCipher instantiates the chosen Crypto++ block cipher and sets its rekey limit
// (CipherHandle::SelectCipher, 0x00BAA070).
func (c *Cipher) selectCipher(selection uint32, key []byte) {
	var (
		blk   cipher.Block
		err   error
		limit uint32 = 0x800
	)
	switch selection % 10 {
	case 0:
		blk, err = cryptopp.NewTEA(key[:16])
	case 1:
		blk, err = cryptopp.NewThreeWay(key[:12])
	case 2:
		blk, err = cryptopp.NewCAST128(key[:16])
	case 3:
		blk, err = cryptopp.NewGOST(key[:32])
	case 4:
		blk, err = cryptopp.NewRC5(key[:16])
	case 5:
		blk, err = cryptopp.NewRC6(key[:16])
	case 6:
		blk, err = cryptopp.NewMARS(key[:16])
	case 7:
		blk, err = cryptopp.NewIDEA(key[:16])
	case 8:
		blk, err = cryptopp.NewGOST(key[:32])
	case 9:
		switch key[0] & 7 {
		case 0:
			blk, err = cryptopp.NewTwofish(key[:16])
			limit = 8
		case 1:
			blk, err = cryptopp.NewDES(key[:8])
			limit = 8
		case 2:
			blk, err = cryptopp.NewDESEDE2(key[:16])
			limit = 8
		case 3:
			blk, err = cryptopp.NewDESEDE3(key[:24])
			limit = 32
		case 4:
			blk, err = cryptopp.NewDESXEX3(key[:24])
			limit = 8
		case 5:
			blk, err = cryptopp.NewSkipjack(key[:10])
			limit = 32
		case 6:
			blk, err = cryptopp.NewSaferK(key[:16])
			limit = 8
		case 7:
			blk, err = cryptopp.NewSaferSK(key[:16])
			limit = 32
		}
	}
	if err != nil {
		panic(err)
	}
	c.block = blk
	c.limit = limit
}

// Encrypt encrypts src in ECB mode with zero-padding and trailing pad-length byte
// (EncryptConcreteBlocks).
func (c *Cipher) Encrypt(src []byte) ([]byte, error) {
	if c.block == nil {
		return nil, ErrCipherNotInit
	}
	bs := c.block.BlockSize()
	padding := 0
	if len(src)%bs != 0 {
		padding = bs - len(src)%bs
	}
	paddedLen := len(src) + padding
	in := make([]byte, paddedLen)
	copy(in, src)

	out := make([]byte, paddedLen+1)
	for off := 0; off < paddedLen; off += bs {
		c.block.Encrypt(out[off:off+bs], in[off:off+bs])
	}
	out[paddedLen] = byte(padding)
	return out, nil
}

// Decrypt decrypts src produced by EncryptConcreteBlocks (DecryptConcreteBlocks).
func (c *Cipher) Decrypt(src []byte) ([]byte, error) {
	if c.block == nil {
		return nil, ErrCipherNotInit
	}
	bs := c.block.BlockSize()
	if len(src) == 0 || len(src)%bs != 1 {
		return nil, ErrInvalidLength
	}
	pad := int(src[len(src)-1])
	outSize := len(src) - pad - 1
	if outSize < 1 || outSize > maxPlainSize {
		return nil, ErrInvalidPad
	}
	out := make([]byte, len(src)-1)
	for off := 0; off < outSize; off += bs {
		c.block.Decrypt(out[off:off+bs], src[off:off+bs])
	}
	return out[:outSize], nil
}
