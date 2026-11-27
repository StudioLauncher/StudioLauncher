package bundle

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"errors"
	"fmt"
	"strings"
)

// Export key design
//
// A key consists of 120 random bits. They are encoded with the RFC 4648
// base32 alphabet (A-Z, 2-7) into 24 characters, followed by 4 characters
// of checksum (20 bits of a SHA-256 over the key). The result is shown in
// seven groups of four, e.g. "K7QF-2M9X-...". The checksum lets the
// importer detect typing errors before attempting decryption.
//
// The key is displayed once as text and as QR code. It is never written to
// disk by the launcher: whoever holds the bundle file but not the key (kept
// on the user's phone) cannot decrypt it, and the launcher project never
// learns the key either.
//
// 120 bits of entropy are far beyond what can be searched exhaustively, so
// the scrypt work factor used by age can stay low and decryption is fast
// even on slow guest computers.

const (
	keyBytes     = 15
	keyChars     = 24
	checksumLen  = 4
	groupSize    = 4
	keyDomainTag = "studiolauncher-export-key-v1"
)

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

// Errors returned by ParseKey.
var (
	ErrKeyFormat   = errors.New("the key has the wrong length or contains invalid characters")
	ErrKeyChecksum = errors.New("the key contains a typing error (checksum mismatch)")
)

// Key is an export key.
type Key struct{ raw [keyBytes]byte }

// NewKey generates a random key.
func NewKey() (Key, error) {
	var k Key
	if _, err := rand.Read(k.raw[:]); err != nil {
		return Key{}, fmt.Errorf("generate key: %w", err)
	}
	return k, nil
}

func (k Key) body() string { return b32.EncodeToString(k.raw[:]) }

func (k Key) checksum() string {
	h := sha256.Sum256(append([]byte(keyDomainTag), k.raw[:]...))
	return b32.EncodeToString(h[:3])[:checksumLen]
}

// String returns the grouped display form.
func (k Key) String() string {
	s := k.body() + k.checksum()
	var groups []string
	for i := 0; i < len(s); i += groupSize {
		groups = append(groups, s[i:i+groupSize])
	}
	return strings.Join(groups, "-")
}

// passphrase is the secret handed to age.
func (k Key) passphrase() string { return k.body() }

// ParseKey parses user input. Separators, white space and case are ignored,
// and the digits 0, 1 and 8, which do not occur in the alphabet, are read as
// the letters O, I and B they are commonly confused with.
func ParseKey(s string) (Key, error) {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		switch {
		case r == '-' || r == ' ' || r == '\t' || r == '\n' || r == '\r':
		case r == '0':
			b.WriteRune('O')
		case r == '1':
			b.WriteRune('I')
		case r == '8':
			b.WriteRune('B')
		default:
			b.WriteRune(r)
		}
	}
	norm := b.String()
	if len(norm) != keyChars+checksumLen {
		return Key{}, ErrKeyFormat
	}
	raw, err := b32.DecodeString(norm[:keyChars])
	if err != nil || len(raw) != keyBytes {
		return Key{}, ErrKeyFormat
	}
	var k Key
	copy(k.raw[:], raw)
	if k.checksum() != norm[keyChars:] {
		return Key{}, ErrKeyChecksum
	}
	return k, nil
}

// QRPayload is the text encoded in the QR code. It is plain text so that any
// phone camera app can display and copy it without a dedicated app. The file
// name helps to match keys and bundles later.
func QRPayload(k Key, fileName string) string {
	return "StudioLauncher\n" + fileName + "\n" + k.String()
}
