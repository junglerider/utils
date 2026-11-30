// Package sequtil provides generic operations on Go iterator sequences.
//
// Iterator-returning functions are lazy and preserve encounter order. Their
// repeatability depends on their inputs. Unless otherwise stated, functions
// that consume an entire sequence require it to be finite.
//
// Set operations use Go equality, a derived comparable key, or a supplied
// equality predicate. Key functions should be stable, and equality predicates
// must define an equivalence relation. Go equality treats NaN as unequal to
// itself. An interface key containing an uncomparable dynamic value panics.
// Comparator-based set operations may take quadratic time.
package sequtil

import "iter"

// Map creates a sequence of values produced by applying f to each input value.
func Map[A, B any](seq iter.Seq[A], f func(A) B) iter.Seq[B] {
	return func(yield func(B) bool) {
		for v := range seq {
			if !yield(f(v)) {
				return
			}
		}
	}
}

// Filter creates a sequence of values for which predicate returns true.
func Filter[T any](seq iter.Seq[T], predicate func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range seq {
			if predicate(v) && !yield(v) {
				return
			}
		}
	}
}

// FlatMap applies f to each value and yields the resulting sequences in order.
func FlatMap[A, B any](seq iter.Seq[A], f func(A) iter.Seq[B]) iter.Seq[B] {
	return func(yield func(B) bool) {
		for v := range seq {
			for result := range f(v) {
				if !yield(result) {
					return
				}
			}
		}
	}
}

// Reduce combines the values from left to right, starting with initial.
func Reduce[T, R any](seq iter.Seq[T], initial R, f func(R, T) R) R {
	result := initial
	for v := range seq {
		result = f(result, v)
	}
	return result
}

// ReduceRight combines slice values from right to left, starting with initial.
func ReduceRight[T, R any](values []T, initial R, f func(R, T) R) R {
	result := initial
	for i := len(values) - 1; i >= 0; i-- {
		result = f(result, values[i])
	}
	return result
}

// CountBy counts values according to the keys returned by key.
func CountBy[T any, K comparable](seq iter.Seq[T], key func(T) K) map[K]int {
	result := make(map[K]int)
	for v := range seq {
		result[key(v)]++
	}
	return result
}

// GroupBy groups values by key, preserving their encounter order within groups.
// The iteration order of the returned map is unspecified.
func GroupBy[T any, K comparable](seq iter.Seq[T], key func(T) K) map[K][]T {
	result := make(map[K][]T)
	for v := range seq {
		k := key(v)
		result[k] = append(result[k], v)
	}
	return result
}

// KeyBy indexes values by key. The last value for each key wins.
func KeyBy[T any, K comparable](seq iter.Seq[T], key func(T) K) map[K]T {
	result := make(map[K]T)
	for v := range seq {
		result[key(v)] = v
	}
	return result
}

// Partition splits values into matching and nonmatching slices, preserving order.
func Partition[T any](seq iter.Seq[T], predicate func(T) bool) (matching, other []T) {
	for v := range seq {
		if predicate(v) {
			matching = append(matching, v)
		} else {
			other = append(other, v)
		}
	}
	return matching, other
}
