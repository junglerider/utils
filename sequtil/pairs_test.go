package sequtil_test

import (
	"iter"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"github.com/junglerider/utils/sequtil"
)

// TestPairs checks pairing, unpairing, and collecting into a map.
func TestPairs(t *testing.T) {
	a := slices.Values([]int{1, 2, 3})
	b := slices.Values([]string{"a", "b"})
	first, second := sequtil.Unzip(sequtil.Zip(a, b))
	if !slices.Equal(first, []int{1, 2}) || !slices.Equal(second, []string{"a", "b"}) {
		t.Fatalf("Zip/Unzip: %v %v", first, second)
	}
	if got := slices.Collect(sequtil.ZipWith(a, b, func(n int, s string) string {
		return s + string(rune('0'+n))
	})); !slices.Equal(got, []string{"a1", "b2"}) {
		t.Fatalf("ZipWith: %v", got)
	}
	x, y := sequtil.UnzipWith(sequtil.Zip(a, b), func(s []int) int { return len(s) }, func(s []string) string { return s[0] })
	if x != 2 || y != "a" {
		t.Fatalf("UnzipWith: %d %q", x, y)
	}
	object := sequtil.ZipObject(sequtil.Zip(slices.Values([]string{"x", "y", "x"}), a))
	if !reflect.DeepEqual(object, map[string]int{"x": 3, "y": 2}) {
		t.Fatalf("ZipObject: %v", object)
	}
	first, second = sequtil.Unzip(sequtil.Zip(slices.Values([]int{}), b))
	if len(first) != 0 || len(second) != 0 {
		t.Fatal("empty zip returned values")
	}
}

// TestZipStopsBothSources checks cleanup after early termination.
func TestZipStopsBothSources(t *testing.T) {
	stoppedA, stoppedB := false, false
	source := func(stopped *bool) iter.Seq[int] {
		return func(yield func(int) bool) {
			defer func() { *stopped = true }()
			for i := 0; i < 3; i++ {
				if !yield(i) {
					return
				}
			}
		}
	}
	for range sequtil.ZipWith(source(&stoppedA), source(&stoppedB), func(a, b int) int { return a + b }) {
		break
	}
	if !stoppedA || !stoppedB {
		t.Fatalf("sources not stopped: %v %v", stoppedA, stoppedB)
	}
}

// TestZipUnequalInputs checks consumption of single-use inputs.
func TestZipUnequalInputs(t *testing.T) {
	visited := 0
	a := func(yield func(int) bool) {
		for i := 0; i < 3; i++ {
			visited++
			if !yield(i) {
				return
			}
		}
	}
	first, second := sequtil.Unzip(sequtil.Zip(a, slices.Values([]int{5})))
	if !slices.Equal(first, []int{0}) || !slices.Equal(second, []int{5}) || visited != 2 {
		t.Fatalf("zip: %v %v, visited %d", first, second, visited)
	}
}

// TestPullAt checks ordering, duplicate selections, and invalid indices.
func TestPullAt(t *testing.T) {
	input := []int{1, 2, 3, 4}
	removed, remaining := sequtil.PullAt(input, 2, 0, 2)
	if !slices.Equal(removed, []int{3, 1, 3}) || !slices.Equal(remaining, []int{2, 4}) || !slices.Equal(input, []int{1, 2, 3, 4}) {
		t.Fatalf("PullAt: %v %v, input %v", removed, remaining, input)
	}
	for _, i := range []int{-1, 4} {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected panic")
				}
			}()
			sequtil.PullAt(input, i)
		})
	}
}
