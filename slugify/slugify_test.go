package slugify_test

import (
	"regexp"
	"sync"
	"testing"

	"github.com/junglerider/utils/slugify"
)

func TestSlugify(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"some string", "some-string"},
		{" foo  bar--baz ", "foo-bar-baz"},
		{"foo, *+~.()'\"!:@ bar", "foo-*+~.()'\"!:@-bar"},
		{"Crème brûlée & ♥", "Creme-brulee-and-love"},
		{"θ ξ Привет العربية", "8-3-Privet-alarbyh"},
		{"₸ © ☢", "kazakhstani-tenge-(c)"},
		{"a\u0308 ä", "a-a"},
		{"a\u00a0\u2003\ufeffb", "a-b"},
		{"a\u0085b", "ab"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := slugify.Slugify(tt.input); got != tt.want {
				t.Errorf("Slugify(%q) = %q; want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestOptions(t *testing.T) {
	if got := slugify.WithReplacement("foo_bar baz", "_"); got != "foo_bar_baz" {
		t.Errorf("replacement = %q", got)
	}
	if got := slugify.WithReplacement("foo bar", ""); got != "foobar" {
		t.Errorf("empty replacement = %q", got)
	}
	if got := slugify.WithReplacement("a b", "$&"); got != "a b" {
		t.Errorf("JavaScript replacement syntax = %q", got)
	}

	options := slugify.DefaultOptions()
	options.Strict = true
	options.Lower = true
	options.Replacement = "_"
	if got := slugify.WithOptions("Foo_@_bar-baz!", options); got != "foo_barbaz" {
		t.Errorf("strict lower = %q", got)
	}
	options = slugify.DefaultOptions()
	options.Trim = false
	if got := slugify.WithOptions(" foo bar ", options); got != "-foo-bar-" {
		t.Errorf("trim disabled = %q", got)
	}
	options = slugify.DefaultOptions()
	options.Remove = regexp.MustCompile(`[*+~.()'"!:@]`)
	if got := slugify.WithOptions("foo * bar ©", options); got != "foo-bar-c" {
		t.Errorf("custom remove = %q", got)
	}
	options.Remove = nil
	options.RemoveString = "o"
	if got := slugify.WithOptions("foo ©", options); got != "f-(c)" {
		t.Errorf("literal remove = %q", got)
	}
	options.RemoveString = ""
	options.Remove = regexp.MustCompile("x")
	if got := slugify.WithOptions("“hello”", options); got != `"hello"` {
		t.Errorf("curly quote mappings = %q", got)
	}
}

func TestLocaleOverrides(t *testing.T) {
	tests := []struct {
		locale string
		input  string
		want   string
	}{
		{"de", "Ärger & ♥", "AErger-und-liebe"},
		{"de", "A\u0308 Ä", "A-AE"},
		{"es", "50% & ♥", "50por-ciento-y-amor"},
		{"fr", "♥ &", "amour-et"},
		{"pt", "♥ &", "amor-e"},
		{"uk", "Г Щ", "H-Shch"},
		{"vi", "Đ", "D"},
		{"da", "Å &", "AA-og"},
		{"nb", "Ø &", "OE-og"},
		{"it", "a & b", "a-e-b"},
		{"nl", "a & b", "a-en-b"},
		{"sv", "Ä &", "AE-och"},
		{"bg", "Щ", "Sht"},
		{"DE", "Ä &", "A-and"},
	}
	for _, tt := range tests {
		t.Run(tt.locale, func(t *testing.T) {
			options := slugify.DefaultOptions()
			options.Locale = tt.locale
			if got := slugify.WithOptions(tt.input, options); got != tt.want {
				t.Errorf("WithOptions(%q, %q) = %q; want %q", tt.input, tt.locale, got, tt.want)
			}
		})
	}
}

func TestExtend(t *testing.T) {
	slugify.Extend(map[rune]string{'☢': "radioactive", '☣': "", '★': "-", '☀': "SUN"})
	if got := slugify.Slugify("unicode ♥ is ☢ ☣ ★ ☀"); got != "unicode-love-is-radioactive-SUN" {
		t.Errorf("extended mappings = %q", got)
	}
	slugify.Extend(map[rune]string{'Ä': "custom"})
	t.Cleanup(func() { slugify.Extend(map[rune]string{'Ä': "A"}) })
	options := slugify.DefaultOptions()
	options.Locale = "de"
	if got := slugify.WithOptions("Ä", options); got != "AE" {
		t.Errorf("locale should override extended default mapping: %q", got)
	}
	if got := slugify.Slugify("Ä"); got != "custom" {
		t.Errorf("extended default mapping = %q", got)
	}
}

func TestConcurrentExtendAndSlugify(t *testing.T) {
	var workers sync.WaitGroup
	for range 4 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for range 100 {
				slugify.Extend(map[rune]string{'☂': "umbrella"})
				slugify.Slugify("☂ example")
			}
		}()
	}
	workers.Wait()
}
