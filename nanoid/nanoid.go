// Package nanoid generates compact, cryptographically random identifiers.
package nanoid

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
)

const (
	// DefaultAlphabet contains the URL-safe characters used by NanoID.
	DefaultAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	// DefaultSize gives a default ID 126 bits of randomness.
	DefaultSize = 21
	// MaxSize limits the memory required for a single ID.
	MaxSize = 1 << 20
)

var (
	// ErrInvalidAlphabet indicates that an alphabet is empty, contains
	// non-ASCII bytes, or contains duplicate characters.
	ErrInvalidAlphabet = errors.New("nanoid: invalid alphabet")
	// ErrInvalidSize indicates that a size is negative or exceeds MaxSize.
	ErrInvalidSize = errors.New("nanoid: invalid size")
)

// New generates a 21-character ID using the URL-safe default alphabet.
func New() (string, error) {
	return generate(rand.Reader, DefaultAlphabet, DefaultSize)
}

// Generate generates an ID using distinct ASCII characters from alphabet.
// Size counts bytes and may be zero; it must not exceed MaxSize.
// A custom alphabet is not necessarily URL-safe.
func Generate(alphabet string, size int) (string, error) {
	return generate(rand.Reader, alphabet, size)
}

func generate(random io.Reader, alphabet string, size int) (string, error) {
	if size < 0 || size > MaxSize {
		return "", fmt.Errorf("%w: %d", ErrInvalidSize, size)
	}
	if len(alphabet) == 0 || len(alphabet) > 128 {
		return "", fmt.Errorf("%w: alphabet must contain 1 to 128 distinct ASCII characters", ErrInvalidAlphabet)
	}
	var seen [256]bool
	for i := 0; i < len(alphabet); i++ {
		c := alphabet[i]
		if c >= 128 || seen[c] {
			return "", fmt.Errorf("%w: characters must be distinct ASCII bytes", ErrInvalidAlphabet)
		}
		seen[c] = true
	}
	if size == 0 {
		return "", nil
	}

	result := make([]byte, size)
	cutoff := 256 - 256%len(alphabet)
	var randomBytes [256]byte
	for written := 0; written < size; {
		count := min(size-written, len(randomBytes))
		if _, err := io.ReadFull(random, randomBytes[:count]); err != nil {
			return "", fmt.Errorf("nanoid: read random bytes: %w", err)
		}
		for _, b := range randomBytes[:count] {
			if int(b) < cutoff {
				result[written] = alphabet[int(b)%len(alphabet)]
				written++
			}
		}
	}
	return string(result), nil
}
