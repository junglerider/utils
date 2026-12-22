package locale_test

import (
	"testing"

	"github.com/junglerider/utils/datefns/internal/locale"
)

func TestEnglishIsBuiltInAndOtherLocalesAreOptIn(t *testing.T) {
	if selected, ok := locale.Lookup("en"); !ok || selected.Code != "en-us" {
		t.Fatalf("English lookup = %#v, %v; want built-in en-US", selected, ok)
	}
	if _, ok := locale.Lookup("fr"); ok {
		t.Fatal("French locale is registered without importing its package")
	}
}
