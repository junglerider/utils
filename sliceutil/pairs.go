package sliceutil

import (
	"iter"
	"slices"

	"github.com/junglerider/utils/sequtil"
)

// Pair holds two corresponding values.
type Pair[A, B any] struct {
	First  A
	Second B
}

// Zip pairs corresponding values from a and b, stopping at the shorter input.
func Zip[A, B any](a []A, b []B) []Pair[A, B] {
	var result []Pair[A, B]
	for first, second := range sequtil.Zip(slices.Values(a), slices.Values(b)) {
		result = append(result, Pair[A, B]{First: first, Second: second})
	}
	return result
}

// ZipWith combines corresponding values from a and b, stopping at the shorter input.
func ZipWith[A, B, R any](a []A, b []B, f func(A, B) R) []R {
	return slices.Collect(sequtil.ZipWith(slices.Values(a), slices.Values(b), f))
}

// pairs yields the values of each pair.
func pairs[A, B any](values []Pair[A, B]) iter.Seq2[A, B] {
	return func(yield func(A, B) bool) {
		for _, pair := range values {
			if !yield(pair.First, pair.Second) {
				return
			}
		}
	}
}

// Unzip collects a slice of pairs into two corresponding slices.
func Unzip[A, B any](values []Pair[A, B]) (first []A, second []B) {
	return sequtil.Unzip(pairs(values))
}

// UnzipWith unzips pairs and applies a function to each resulting slice.
func UnzipWith[A, B, X, Y any](values []Pair[A, B], first func([]A) X, second func([]B) Y) (X, Y) {
	return sequtil.UnzipWith(pairs(values), first, second)
}

// ZipObject builds a map from corresponding keys and values, stopping at the
// shorter input. Later values replace earlier values for the same key.
func ZipObject[K comparable, V any](keys []K, values []V) map[K]V {
	return sequtil.ZipObject(sequtil.Zip(slices.Values(keys), slices.Values(values)))
}

// PullAt returns the values at indices in the order requested and a copy of
// values with those positions removed. Duplicate indices appear repeatedly in
// the first result but are removed only once. It panics on an invalid index.
func PullAt[T any](values []T, indices ...int) (removed, remaining []T) {
	return sequtil.PullAt(values, indices...)
}
