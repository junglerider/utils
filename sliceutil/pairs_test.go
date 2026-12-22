package sliceutil_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/junglerider/utils/sliceutil"
)

// TestPairs checks conversions, aggregation, and unequal input lengths.
func TestPairs(t *testing.T) {
	a := []int{1, 2, 3}
	b := []string{"a", "b"}
	pairs := sliceutil.Zip(a, b)
	if want := []sliceutil.Pair[int, string]{{First: 1, Second: "a"}, {First: 2, Second: "b"}}; !slices.Equal(pairs, want) {
		t.Fatalf("Zip: %v", pairs)
	}
	first, second := sliceutil.Unzip(pairs)
	if !slices.Equal(first, []int{1, 2}) || !slices.Equal(second, b) {
		t.Errorf("Unzip: %v %v", first, second)
	}
	if got := sliceutil.ZipWith(a, b, func(v int, s string) string { return s + string(rune('0'+v)) }); !slices.Equal(got, []string{"a1", "b2"}) {
		t.Errorf("ZipWith: %v", got)
	}
	x, y := sliceutil.UnzipWith(pairs, func(v []int) int { return v[0] + v[1] }, func(v []string) string { return v[0] + v[1] })
	if x != 3 || y != "ab" {
		t.Errorf("UnzipWith: %d %q", x, y)
	}
	object := sliceutil.ZipObject([]string{"x", "y", "x", "ignored"}, a)
	if !reflect.DeepEqual(object, map[string]int{"x": 3, "y": 2}) {
		t.Errorf("ZipObject: %v", object)
	}
}

// TestEmptyPairs checks empty slice and map results.
func TestEmptyPairs(t *testing.T) {
	if sliceutil.Zip([]int{1}, []string{}) != nil || sliceutil.ZipWith([]int{}, []string{"x"}, func(int, string) bool { return true }) != nil {
		t.Error("empty zip should be nil")
	}
	a, b := sliceutil.Unzip([]sliceutil.Pair[int, string]{})
	if a != nil || b != nil {
		t.Errorf("empty Unzip: %v %v", a, b)
	}
	if got := sliceutil.ZipObject([]int{}, []string{"x"}); got == nil || len(got) != 0 {
		t.Errorf("empty ZipObject: %v", got)
	}
}

// TestPullAt checks the consistency wrapper and its invalid-index behavior.
func TestPullAt(t *testing.T) {
	input := []int{1, 2, 3, 4}
	removed, remaining := sliceutil.PullAt(input, 2, 0, 2)
	if !slices.Equal(removed, []int{3, 1, 3}) || !slices.Equal(remaining, []int{2, 4}) || !slices.Equal(input, []int{1, 2, 3, 4}) {
		t.Fatalf("PullAt: %v %v; input %v", removed, remaining, input)
	}
	defer func() {
		if recover() == nil {
			t.Error("expected panic for invalid index")
		}
	}()
	sliceutil.PullAt(input, -1)
}
