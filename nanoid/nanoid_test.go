package nanoid

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
)

func TestGenerateSampling(t *testing.T) {
	t.Run("power of two", func(t *testing.T) {
		got, err := generate(bytes.NewReader([]byte{0, 63, 64, 255}), DefaultAlphabet, 4)
		if err != nil || got != "A_A_" {
			t.Fatalf("generate() = %q, %v; want A_A_", got, err)
		}
	})

	t.Run("rejection and uniform mapping", func(t *testing.T) {
		random := []byte{250, 251, 252, 253, 254, 255}
		for i := 0; i < 250; i++ {
			random = append(random, byte(i))
		}
		got, err := generate(bytes.NewReader(random), "0123456789", 250)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range "0123456789" {
			if count := strings.Count(got, string(c)); count != 25 {
				t.Errorf("count of %q = %d; want 25", c, count)
			}
		}
	})
}

func TestGenerateValidation(t *testing.T) {
	tests := []struct {
		name, alphabet string
		size           int
		wantErr        error
	}{
		{"empty alphabet", "", 0, ErrInvalidAlphabet},
		{"duplicate", "abca", 1, ErrInvalidAlphabet},
		{"non-ascii", "aé", 1, ErrInvalidAlphabet},
		{"too many characters", strings.Repeat("a", 129), 1, ErrInvalidAlphabet},
		{"negative size", "a", -1, ErrInvalidSize},
		{"size above limit", "a", MaxSize + 1, ErrInvalidSize},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := generate(bytes.NewReader(nil), tt.alphabet, tt.size)
			if got != "" || !errors.Is(err, tt.wantErr) {
				t.Errorf("generate() = %q, %v; want empty ID and %v", got, err, tt.wantErr)
			}
		})
	}

	got, err := generate(bytes.NewReader(nil), "a", 0)
	if got != "" || err != nil {
		t.Errorf("zero size = %q, %v; want empty ID and nil", got, err)
	}
	got, err = generate(bytes.NewReader([]byte{255, 0}), "a", 2)
	if got != "aa" || err != nil {
		t.Errorf("single-character alphabet = %q, %v; want aa", got, err)
	}
}

func TestGenerateReaderErrors(t *testing.T) {
	_, err := generate(bytes.NewReader([]byte{250, 251, 0}), "0123456789", 2)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("generate() error = %v; want io.ErrUnexpectedEOF", err)
	}

	readErr := errors.New("random source failed")
	_, err = generate(errorReader{readErr}, "ab", 1)
	if !errors.Is(err, readErr) {
		t.Errorf("generate() error = %v; want %v", err, readErr)
	}
}

func TestGenerateLimits(t *testing.T) {
	alphabet := make([]byte, 128)
	for i := range alphabet {
		alphabet[i] = byte(i)
	}
	got, err := generate(bytes.NewReader([]byte{127}), string(alphabet), 1)
	if err != nil || got != "\x7f" {
		t.Fatalf("128-character alphabet = %q, %v; want DEL", got, err)
	}

	got, err = generate(bytes.NewReader(make([]byte, MaxSize)), "ab", MaxSize)
	if err != nil || len(got) != MaxSize || strings.Trim(got, "a") != "" {
		t.Errorf("maximum size: length = %d, error = %v; want %d a characters", len(got), err, MaxSize)
	}
}

type errorReader struct{ err error }

func (r errorReader) Read([]byte) (int, error) { return 0, r.err }

func TestPublicGeneration(t *testing.T) {
	var wg sync.WaitGroup
	for range 32 {
		wg.Go(func() {
			id, err := New()
			if err != nil {
				t.Error(err)
				return
			}
			if len(id) != DefaultSize || strings.Trim(id, DefaultAlphabet) != "" {
				t.Errorf("New() returned invalid ID %q", id)
			}
			custom, err := Generate("abc", 100)
			if err != nil {
				t.Error(err)
				return
			}
			if len(custom) != 100 || strings.Trim(custom, "abc") != "" {
				t.Errorf("Generate() returned invalid ID %q", custom)
			}
		})
	}
	wg.Wait()
}

func BenchmarkGenerate(b *testing.B) {
	for _, tt := range []struct {
		name, alphabet string
	}{
		{"default", DefaultAlphabet},
		{"decimal", "0123456789"},
	} {
		b.Run(tt.name, func(b *testing.B) {
			for b.Loop() {
				if _, err := Generate(tt.alphabet, DefaultSize); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
