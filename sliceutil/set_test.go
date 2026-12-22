package sliceutil_test

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/junglerider/utils/sliceutil"
)

// TestSetOperations checks all variants, ordering, and duplicate handling.
func TestSetOperations(t *testing.T) {
	a := []string{"B", "a", "b", "c"}
	b := []string{"C", "d", "c"}
	c := []string{"c", "e"}
	key := strings.ToLower
	equal := strings.EqualFold
	tests := []struct {
		name string
		got  []string
		want []string
	}{
		{"uniq", sliceutil.Uniq(a), []string{"B", "a", "b", "c"}},
		{"uniqBy", sliceutil.UniqBy(a, key), []string{"B", "a", "c"}},
		{"uniqWith", sliceutil.UniqWith(a, equal), []string{"B", "a", "c"}},
		{"union", sliceutil.Union(a, b, c), []string{"B", "a", "b", "c", "C", "d", "e"}},
		{"unionBy", sliceutil.UnionBy(key, a, b, c), []string{"B", "a", "c", "d", "e"}},
		{"unionWith", sliceutil.UnionWith(equal, a, b, c), []string{"B", "a", "c", "d", "e"}},
		{"difference", sliceutil.Difference(a, b), []string{"B", "a", "b"}},
		{"differenceBy", sliceutil.DifferenceBy(a, key, b), []string{"B", "a", "b"}},
		{"differenceWith", sliceutil.DifferenceWith(a, equal, b), []string{"B", "a", "b"}},
		{"intersection", sliceutil.Intersection(a, b, c), []string{"c"}},
		{"intersectionBy", sliceutil.IntersectionBy(a, key, b, c), []string{"c"}},
		{"intersectionWith", sliceutil.IntersectionWith(a, equal, b, c), []string{"c"}},
		{"xor", sliceutil.Xor(a, b, c), []string{"B", "a", "b", "C", "d", "e"}},
		{"xorBy", sliceutil.XorBy(key, a, b, c), []string{"B", "a", "d", "e"}},
		{"xorWith", sliceutil.XorWith(equal, a, b, c), []string{"B", "a", "d", "e"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !slices.Equal(tt.got, tt.want) {
				t.Errorf("got %v, want %v", tt.got, tt.want)
			}
		})
	}
	if !slices.Equal(a, []string{"B", "a", "b", "c"}) || !slices.Equal(b, []string{"C", "d", "c"}) {
		t.Fatal("input modified")
	}
}

// TestSetEdgeCases checks non-comparable values, NaNs, and empty inputs.
func TestSetEdgeCases(t *testing.T) {
	values := [][]int{{1}, {1}, {2}}
	key := func(v []int) int { return v[0] }
	equal := func(a, b []int) bool { return slices.Equal(a, b) }
	for _, got := range [][][]int{sliceutil.UniqBy(values, key), sliceutil.UniqWith(values, equal)} {
		if len(got) != 2 || got[0][0] != 1 || got[1][0] != 2 {
			t.Errorf("non-comparable values: %v", got)
		}
	}
	nan := math.NaN()
	if got := sliceutil.Uniq([]float64{nan, nan}); len(got) != 2 {
		t.Errorf("NaN should use Go equality: %v", got)
	}
	if sliceutil.Union[int]() != nil || sliceutil.Xor[int]() != nil || sliceutil.Uniq([]int{}) != nil {
		t.Error("empty result should be nil")
	}
	if got := sliceutil.Difference([]int{1, 1}); !slices.Equal(got, []int{1, 1}) {
		t.Errorf("Difference with no other input: %v", got)
	}
	if got := sliceutil.Intersection([]int{1, 1}); !slices.Equal(got, []int{1}) {
		t.Errorf("Intersection with no other input: %v", got)
	}
}
