// Package sliceutil provides eager generic operations on slices.
//
// Functions do not modify their input slices. Returned slices contain shallow
// copies of their elements and are nil when no values are produced. Map
// results are non-nil, and their iteration order is unspecified.
//
// Set operations use Go equality, a derived comparable key, or a supplied
// equality predicate. Key functions should be stable, and equality predicates
// must define an equivalence relation. Go equality treats NaN as unequal to
// itself. An interface key containing an uncomparable dynamic value panics.
// Comparator-based set operations may take quadratic time.
package sliceutil

import (
	"iter"
	"slices"

	"github.com/junglerider/utils/sequtil"
)

// Map creates a slice of values produced by applying f to each input value.
func Map[A, B any](values []A, f func(A) B) []B {
	return slices.Collect(sequtil.Map(slices.Values(values), f))
}

// Filter creates a slice of values for which predicate returns true.
func Filter[T any](values []T, predicate func(T) bool) []T {
	return slices.Collect(sequtil.Filter(slices.Values(values), predicate))
}

// FlatMap applies f to each value and concatenates the resulting slices.
func FlatMap[A, B any](values []A, f func(A) []B) []B {
	return slices.Collect(sequtil.FlatMap(slices.Values(values), func(v A) iter.Seq[B] {
		return slices.Values(f(v))
	}))
}

// Reduce combines the values from left to right, starting with initial.
func Reduce[T, R any](values []T, initial R, f func(R, T) R) R {
	return sequtil.Reduce(slices.Values(values), initial, f)
}

// ReduceRight combines the values from right to left, starting with initial.
func ReduceRight[T, R any](values []T, initial R, f func(R, T) R) R {
	return sequtil.ReduceRight(values, initial, f)
}

// CountBy counts values according to the keys returned by key.
func CountBy[T any, K comparable](values []T, key func(T) K) map[K]int {
	return sequtil.CountBy(slices.Values(values), key)
}

// GroupBy groups values by key, preserving their order within groups.
func GroupBy[T any, K comparable](values []T, key func(T) K) map[K][]T {
	return sequtil.GroupBy(slices.Values(values), key)
}

// KeyBy indexes values by key. The last value for each key wins.
func KeyBy[T any, K comparable](values []T, key func(T) K) map[K]T {
	return sequtil.KeyBy(slices.Values(values), key)
}

// Partition splits values into matching and nonmatching slices, preserving order.
func Partition[T any](values []T, predicate func(T) bool) (matching, other []T) {
	return sequtil.Partition(slices.Values(values), predicate)
}
