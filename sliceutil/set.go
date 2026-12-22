package sliceutil

import (
	"iter"
	"slices"

	"github.com/junglerider/utils/sequtil"
)

// sequences converts slices to their corresponding value iterators.
func sequences[T any](values [][]T) []iter.Seq[T] {
	result := make([]iter.Seq[T], len(values))
	for i, v := range values {
		result[i] = slices.Values(v)
	}
	return result
}

// Uniq returns the first occurrence of each distinct value, using Go equality.
func Uniq[T comparable](values []T) []T {
	return slices.Collect(sequtil.Uniq(slices.Values(values)))
}

// UniqBy returns the first value for each key, using Go equality on keys.
func UniqBy[T any, K comparable](values []T, key func(T) K) []T {
	return slices.Collect(sequtil.UniqBy(slices.Values(values), key))
}

// UniqWith returns the first value in each equivalence class according to equal.
func UniqWith[T any](values []T, equal func(T, T) bool) []T {
	return slices.Collect(sequtil.UniqWith(slices.Values(values), equal))
}

// Union returns distinct values from inputs in first-encounter order.
func Union[T comparable](values ...[]T) []T {
	return slices.Collect(sequtil.Union(sequences(values)...))
}

// UnionBy returns the first value for each key across the inputs.
func UnionBy[T any, K comparable](key func(T) K, values ...[]T) []T {
	return slices.Collect(sequtil.UnionBy(key, sequences(values)...))
}

// UnionWith returns the first value in each equivalence class across the inputs.
func UnionWith[T any](equal func(T, T) bool, values ...[]T) []T {
	return slices.Collect(sequtil.UnionWith(equal, sequences(values)...))
}

// Difference returns values absent from the other inputs, preserving duplicates.
func Difference[T comparable](values []T, others ...[]T) []T {
	return slices.Collect(sequtil.Difference(slices.Values(values), sequences(others)...))
}

// DifferenceBy is Difference comparing derived keys with Go equality.
func DifferenceBy[T any, K comparable](values []T, key func(T) K, others ...[]T) []T {
	return slices.Collect(sequtil.DifferenceBy(slices.Values(values), key, sequences(others)...))
}

// DifferenceWith is Difference using equal to compare values.
func DifferenceWith[T any](values []T, equal func(T, T) bool, others ...[]T) []T {
	return slices.Collect(sequtil.DifferenceWith(slices.Values(values), equal, sequences(others)...))
}

// Intersection returns distinct values present in every input, ordered by the first input.
func Intersection[T comparable](values []T, others ...[]T) []T {
	return slices.Collect(sequtil.Intersection(slices.Values(values), sequences(others)...))
}

// IntersectionBy is Intersection comparing derived keys with Go equality.
func IntersectionBy[T any, K comparable](values []T, key func(T) K, others ...[]T) []T {
	return slices.Collect(sequtil.IntersectionBy(slices.Values(values), key, sequences(others)...))
}

// IntersectionWith is Intersection using equal to compare values.
func IntersectionWith[T any](values []T, equal func(T, T) bool, others ...[]T) []T {
	return slices.Collect(sequtil.IntersectionWith(slices.Values(values), equal, sequences(others)...))
}

// Xor returns distinct values present in exactly one input, in first-encounter order.
func Xor[T comparable](values ...[]T) []T {
	return slices.Collect(sequtil.Xor(sequences(values)...))
}

// XorBy is Xor comparing derived keys with Go equality.
func XorBy[T any, K comparable](key func(T) K, values ...[]T) []T {
	return slices.Collect(sequtil.XorBy(key, sequences(values)...))
}

// XorWith is Xor using equal to compare values.
func XorWith[T any](equal func(T, T) bool, values ...[]T) []T {
	return slices.Collect(sequtil.XorWith(equal, sequences(values)...))
}
