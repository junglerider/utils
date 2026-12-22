package sequtil_test

import (
	"iter"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/junglerider/utils/sequtil"
)

// TestSetOperations checks all equality variants and repeatable inputs.
func TestSetOperations(t *testing.T) {
	a := slices.Values([]string{"b", "a", "b", "c"})
	b := slices.Values([]string{"c", "d", "c"})
	c := slices.Values([]string{"c", "e"})
	key := func(v string) string { return v }
	equal := func(a, b string) bool { return a == b }
	tests := []struct {
		name string
		seq  iter.Seq[string]
		want []string
	}{
		{"uniq", sequtil.Uniq(a), []string{"b", "a", "c"}},
		{"uniqBy", sequtil.UniqBy(a, key), []string{"b", "a", "c"}},
		{"uniqWith", sequtil.UniqWith(a, equal), []string{"b", "a", "c"}},
		{"union", sequtil.Union(a, b, c), []string{"b", "a", "c", "d", "e"}},
		{"unionBy", sequtil.UnionBy(key, a, b, c), []string{"b", "a", "c", "d", "e"}},
		{"unionWith", sequtil.UnionWith(equal, a, b, c), []string{"b", "a", "c", "d", "e"}},
		{"difference", sequtil.Difference(a, b), []string{"b", "a", "b"}},
		{"differenceBy", sequtil.DifferenceBy(a, key, b), []string{"b", "a", "b"}},
		{"differenceWith", sequtil.DifferenceWith(a, equal, b), []string{"b", "a", "b"}},
		{"intersection", sequtil.Intersection(a, b, c), []string{"c"}},
		{"intersectionBy", sequtil.IntersectionBy(a, key, b, c), []string{"c"}},
		{"intersectionWith", sequtil.IntersectionWith(a, equal, b, c), []string{"c"}},
		{"xor", sequtil.Xor(a, b, c), []string{"b", "a", "d", "e"}},
		{"xorBy", sequtil.XorBy(key, a, b, c), []string{"b", "a", "d", "e"}},
		{"xorWith", sequtil.XorWith(equal, a, b, c), []string{"b", "a", "d", "e"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i := 0; i < 2; i++ {
				if got := slices.Collect(tt.seq); !slices.Equal(got, tt.want) {
					t.Fatalf("iteration %d: got %v, want %v", i, got, tt.want)
				}
			}
		})
	}
}

// TestSetKeysComparatorsAndEmptyInputs checks custom equivalence and edge cases.
func TestSetKeysComparatorsAndEmptyInputs(t *testing.T) {
	type item struct {
		name string
		data []int
	}
	a := slices.Values([]item{{"A", []int{1}}, {"a", []int{2}}, {"B", nil}})
	b := slices.Values([]item{{"b", nil}})
	key := func(v item) string { return strings.ToLower(v.name) }
	equal := func(a, b item) bool { return strings.EqualFold(a.name, b.name) }
	for _, result := range []iter.Seq[item]{
		sequtil.DifferenceBy(a, key, b),
		sequtil.DifferenceWith(a, equal, b),
	} {
		got := slices.Collect(result)
		if len(got) != 2 || got[0].name != "A" || got[1].name != "a" {
			t.Fatalf("difference: %v", got)
		}
	}
	for _, result := range []iter.Seq[item]{
		sequtil.IntersectionBy(a, key, b),
		sequtil.IntersectionWith(a, equal, b),
	} {
		got := slices.Collect(result)
		if len(got) != 1 || got[0].name != "B" {
			t.Fatalf("intersection: %v", got)
		}
	}
	for _, result := range []iter.Seq[item]{
		sequtil.XorBy(key, a, b),
		sequtil.XorWith(equal, a, b),
	} {
		got := slices.Collect(result)
		if len(got) != 1 || got[0].name != "A" {
			t.Fatalf("xor: %v", got)
		}
	}
	if got := slices.Collect(sequtil.Intersection(slices.Values([]int{1, 1, 2}))); !slices.Equal(got, []int{1, 2}) {
		t.Fatalf("intersection without other inputs: %v", got)
	}
	if got := slices.Collect(sequtil.Difference(slices.Values([]int{1, 1}))); !slices.Equal(got, []int{1, 1}) {
		t.Fatalf("difference without other inputs: %v", got)
	}
	if got := slices.Collect(sequtil.Xor[int]()); len(got) != 0 {
		t.Fatalf("empty xor: %v", got)
	}
	nan := math.NaN()
	if got := slices.Collect(sequtil.Uniq(slices.Values([]float64{nan, nan}))); len(got) != 2 {
		t.Fatalf("NaN should use Go equality: %v", got)
	}
}

// TestSetLazinessAndEarlyStop checks consumption boundaries for set operations.
func TestSetLazinessAndEarlyStop(t *testing.T) {
	for _, makeResult := range []struct {
		name string
		fn   func(iter.Seq[int]) iter.Seq[int]
		want int
	}{
		{"uniq", func(s iter.Seq[int]) iter.Seq[int] { return sequtil.Uniq(s) }, 1},
		{"union", func(s iter.Seq[int]) iter.Seq[int] { return sequtil.Union(s, s) }, 1},
		{"difference", func(s iter.Seq[int]) iter.Seq[int] {
			return sequtil.Difference(s, slices.Values([]int{9}))
		}, 1},
		{"intersection", func(s iter.Seq[int]) iter.Seq[int] {
			return sequtil.Intersection(s, slices.Values([]int{0, 1, 2}))
		}, 1},
		{"xor", func(s iter.Seq[int]) iter.Seq[int] { return sequtil.Xor(s) }, 3},
	} {
		t.Run(makeResult.name, func(t *testing.T) {
			visited := 0
			source := func(yield func(int) bool) {
				for i := 0; i < 3; i++ {
					visited++
					if !yield(i) {
						return
					}
				}
			}
			seq := makeResult.fn(source)
			if visited != 0 {
				t.Fatal("consumed input eagerly")
			}
			for range seq {
				break
			}
			if visited != makeResult.want {
				t.Fatalf("visited %d, want %d", visited, makeResult.want)
			}
		})
	}
}

// TestSingleUseSequence checks continuation of a single-use iterator.
func TestSingleUseSequence(t *testing.T) {
	i := 0
	source := func(yield func(int) bool) {
		for i < 3 {
			v := i
			i++
			if !yield(v) {
				return
			}
		}
	}
	result := sequtil.Uniq(source)
	for range result {
		break
	}
	if got := slices.Collect(result); !slices.Equal(got, []int{1, 2}) {
		t.Fatalf("single-use sequence: %v", got)
	}
}
