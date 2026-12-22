package sliceutil_test

import (
	"reflect"
	"slices"
	"strconv"
	"testing"

	"github.com/junglerider/utils/sliceutil"
)

// TestSequenceOperations checks slice transformations and aggregations.
func TestSequenceOperations(t *testing.T) {
	input := []int{1, 2, 3, 4}
	if got := sliceutil.Map(input, strconv.Itoa); !slices.Equal(got, []string{"1", "2", "3", "4"}) {
		t.Errorf("Map: %v", got)
	}
	even := func(v int) bool { return v%2 == 0 }
	if got := sliceutil.Filter(input, even); !slices.Equal(got, []int{2, 4}) {
		t.Errorf("Filter: %v", got)
	}
	if got := sliceutil.FlatMap(input, func(v int) []int {
		if even(v) {
			return nil
		}
		return []int{v, -v}
	}); !slices.Equal(got, []int{1, -1, 3, -3}) {
		t.Errorf("FlatMap: %v", got)
	}
	if got := sliceutil.Reduce(input, 10, func(acc, v int) int { return acc + v }); got != 20 {
		t.Errorf("Reduce: %d", got)
	}
	if got := sliceutil.ReduceRight(input, "", func(acc string, v int) string { return acc + strconv.Itoa(v) }); got != "4321" {
		t.Errorf("ReduceRight: %q", got)
	}
	if got := sliceutil.CountBy(input, even); !reflect.DeepEqual(got, map[bool]int{true: 2, false: 2}) {
		t.Errorf("CountBy: %v", got)
	}
	if got := sliceutil.GroupBy(input, even); !reflect.DeepEqual(got, map[bool][]int{true: {2, 4}, false: {1, 3}}) {
		t.Errorf("GroupBy: %v", got)
	}
	if got := sliceutil.KeyBy(input, even); !reflect.DeepEqual(got, map[bool]int{true: 4, false: 3}) {
		t.Errorf("KeyBy: %v", got)
	}
	matching, other := sliceutil.Partition(input, even)
	if !slices.Equal(matching, []int{2, 4}) || !slices.Equal(other, []int{1, 3}) {
		t.Errorf("Partition: %v %v", matching, other)
	}
	matching[0] = 100
	if !slices.Equal(input, []int{1, 2, 3, 4}) {
		t.Errorf("input modified: %v", input)
	}
}

// TestEmptySequenceOperations checks nil results and initial accumulator values.
func TestEmptySequenceOperations(t *testing.T) {
	var input []int
	if got := sliceutil.Map(input, strconv.Itoa); got != nil {
		t.Errorf("Map empty = %v, want nil", got)
	}
	if got := sliceutil.Filter([]int{1}, func(int) bool { return false }); got != nil {
		t.Errorf("Filter empty = %v, want nil", got)
	}
	if got := sliceutil.FlatMap(input, func(int) []int { t.Fatal("unexpected call"); return nil }); got != nil {
		t.Errorf("FlatMap empty = %v, want nil", got)
	}
	if got := sliceutil.Reduce(input, 7, func(a, v int) int { return a + v }); got != 7 {
		t.Errorf("Reduce empty = %d", got)
	}
	if got := sliceutil.ReduceRight(input, 7, func(a, v int) int { return a + v }); got != 7 {
		t.Errorf("ReduceRight empty = %d", got)
	}
	key := func(v int) int { return v }
	if sliceutil.CountBy(input, key) == nil || sliceutil.GroupBy(input, key) == nil || sliceutil.KeyBy(input, key) == nil {
		t.Error("empty map result should be non-nil")
	}
	a, b := sliceutil.Partition(input, func(int) bool { return true })
	if a != nil || b != nil {
		t.Errorf("Partition empty = %v %v", a, b)
	}
}
