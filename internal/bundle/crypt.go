package bundle

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"filippo.io/age"
)

// Encrypted bundles use the age file format (https://age-encryption.org)
// with a passphrase (scrypt) recipient. age is a widely reviewed, simple
// format with a reference implementation in Go; using it avoids inventing a
// custom container and allows decrypting a bundle with the standalone "age"
// tool in an emergency (passphrase = the first 24 key characters without
// separators).

// scryptWorkFactor is log2 of the scrypt cost. The key has 120 bits of
// entropy, so key stretching is not what protects it; 15 keeps decryption
// well below a second on slow machines.
const scryptWorkFactor = 15

// ageMagic is the first line of every age file.
var ageMagic = []byte("age-encryption.org/")

// ErrWrongKey is returned when a bundle cannot be decrypted with the key.
var ErrWrongKey = errors.New("the key does not match this file")

// IsEncrypted reports whether header (the first bytes of a file) belongs to
// an age encrypted file.
func IsEncrypted(header []byte) bool { return bytes.HasPrefix(header, ageMagic) }

func encryptWriter(w io.Writer, k Key) (io.WriteCloser, error) {
	r, err := age.NewScryptRecipient(k.passphrase())
	if err != nil {
		return nil, err
	}
	r.SetWorkFactor(scryptWorkFactor)
	return age.Encrypt(w, r)
}

func decryptReader(r io.Reader, k Key) (io.Reader, error) {
	id, err := age.NewScryptIdentity(k.passphrase())
	if err != nil {
		return nil, err
	}
	out, err := age.Decrypt(r, id)
	if err != nil {
		var nomatch *age.NoIdentityMatchError
		if errors.As(err, &nomatch) {
			return nil, ErrWrongKey
		}
		return nil, fmt.Errorf("decrypt: %w", err)
	}
	return out, nil
}
