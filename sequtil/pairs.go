package sequtil

import "iter"

// Zip pairs corresponding values from a and b, stopping at the shorter input.
// It may consume one extra value from a when b is shorter.
func Zip[A, B any](a iter.Seq[A], b iter.Seq[B]) iter.Seq2[A, B] {
	return func(yield func(A, B) bool) {
		next, stop := iter.Pull(b)
		defer stop()
		for x := range a {
			y, ok := next()
			if !ok || !yield(x, y) {
				return
			}
		}
	}
}

// ZipWith combines corresponding values from a and b using f, stopping at the
// shorter input. It may consume one extra value from a when b is shorter.
func ZipWith[A, B, R any](a iter.Seq[A], b iter.Seq[B], f func(A, B) R) iter.Seq[R] {
	return func(yield func(R) bool) {
		for x, y := range Zip(a, b) {
			if !yield(f(x, y)) {
				return
			}
		}
	}
}

// Unzip collects a sequence of pairs into two corresponding slices.
func Unzip[A, B any](seq iter.Seq2[A, B]) (first []A, second []B) {
	for a, b := range seq {
		first = append(first, a)
		second = append(second, b)
	}
	return first, second
}

// UnzipWith collects pairs and applies a function to each resulting slice.
func UnzipWith[A, B, X, Y any](seq iter.Seq2[A, B], first func([]A) X, second func([]B) Y) (X, Y) {
	a, b := Unzip(seq)
	return first(a), second(b)
}

// ZipObject builds a map from pairs. Later values replace earlier values for
// the same key. Combine Zip with ZipObject to use separate key and value inputs.
func ZipObject[K comparable, V any](seq iter.Seq2[K, V]) map[K]V {
	result := make(map[K]V)
	for k, v := range seq {
		result[k] = v
	}
	return result
}

// PullAt returns the values at indices in the order requested and a copy of
// values with those positions removed. Duplicate indices appear repeatedly in
// the first result but are removed only once. It panics on an invalid index.
func PullAt[T any](values []T, indices ...int) (removed, remaining []T) {
	selected := make(map[int]struct{}, len(indices))
	for _, i := range indices {
		if i < 0 || i >= len(values) {
			panic("sequtil: PullAt index out of range")
		}
		removed = append(removed, values[i])
		selected[i] = struct{}{}
	}
	for i, v := range values {
		if _, ok := selected[i]; !ok {
			remaining = append(remaining, v)
		}
	}
	return removed, remaining
}
