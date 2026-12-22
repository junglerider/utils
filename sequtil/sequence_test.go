package sequtil_test

import (
	"iter"
	"reflect"
	"slices"
	"testing"

	"github.com/junglerider/utils/sequtil"
)

// TestSequenceOperations checks transformations and terminal operations.
func TestSequenceOperations(t *testing.T) {
	input := slices.Values([]int{1, 2, 3, 4})
	if got := slices.Collect(sequtil.Map(input, func(v int) int { return v * 2 })); !slices.Equal(got, []int{2, 4, 6, 8}) {
		t.Fatalf("Map: %v", got)
	}
	if got := slices.Collect(sequtil.Filter(input, func(v int) bool { return v%2 == 0 })); !slices.Equal(got, []int{2, 4}) {
		t.Fatalf("Filter: %v", got)
	}
	flat := sequtil.FlatMap(input, func(v int) iter.Seq[int] {
		return slices.Values([]int{v, -v})
	})
	if got := slices.Collect(flat); !slices.Equal(got, []int{1, -1, 2, -2, 3, -3, 4, -4}) {
		t.Fatalf("FlatMap: %v", got)
	}
	if got := sequtil.Reduce(input, 10, func(a, v int) int { return a + v }); got != 20 {
		t.Fatalf("Reduce: %d", got)
	}
	if got := sequtil.ReduceRight([]string{"a", "b", "c"}, "", func(a, v string) string { return a + v }); got != "cba" {
		t.Fatalf("ReduceRight: %q", got)
	}
	if got := sequtil.Reduce(slices.Values([]int{}), 42, func(a, v int) int { return a + v }); got != 42 {
		t.Fatalf("empty Reduce: %d", got)
	}
	even := func(v int) bool { return v%2 == 0 }
	if got := sequtil.CountBy(input, even); !reflect.DeepEqual(got, map[bool]int{true: 2, false: 2}) {
		t.Fatalf("CountBy: %v", got)
	}
	if got := sequtil.GroupBy(input, even); !reflect.DeepEqual(got, map[bool][]int{true: {2, 4}, false: {1, 3}}) {
		t.Fatalf("GroupBy: %v", got)
	}
	if got := sequtil.KeyBy(input, even); !reflect.DeepEqual(got, map[bool]int{true: 4, false: 3}) {
		t.Fatalf("KeyBy: %v", got)
	}
	yes, no := sequtil.Partition(input, even)
	if !slices.Equal(yes, []int{2, 4}) || !slices.Equal(no, []int{1, 3}) {
		t.Fatalf("Partition: %v, %v", yes, no)
	}
}

// TestSequenceLazinessAndStop checks lazy execution and early termination.
func TestSequenceLazinessAndStop(t *testing.T) {
	for _, wrap := range []struct {
		name string
		fn   func(iter.Seq[int]) iter.Seq[int]
	}{
		{"map", func(s iter.Seq[int]) iter.Seq[int] { return sequtil.Map(s, func(v int) int { return v }) }},
		{"filter", func(s iter.Seq[int]) iter.Seq[int] { return sequtil.Filter(s, func(int) bool { return true }) }},
		{"flatMap", func(s iter.Seq[int]) iter.Seq[int] {
			return sequtil.FlatMap(s, func(v int) iter.Seq[int] { return slices.Values([]int{v, v}) })
		}},
	} {
		t.Run(wrap.name, func(t *testing.T) {
			visited := 0
			input := func(yield func(int) bool) {
				for i := 0; i < 10; i++ {
					visited++
					if !yield(i) {
						return
					}
				}
			}
			result := wrap.fn(input)
			if visited != 0 {
				t.Fatal("consumed input eagerly")
			}
			for range result {
				break
			}
			if visited != 1 {
				t.Fatalf("visited %d values, want 1", visited)
			}
		})
	}
}
