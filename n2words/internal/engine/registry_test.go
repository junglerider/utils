package engine_test

import (
	"errors"
	"testing"

	"github.com/junglerider/utils/n2words/internal/engine"
)

func TestLocaleMustBeRegistered(t *testing.T) {
	if _, err := engine.Cardinal("42", "de-DE"); !errors.Is(err, engine.ErrUnsupportedLanguage) {
		t.Fatalf("Cardinal with unregistered locale error = %v; want ErrUnsupportedLanguage", err)
	}
}
