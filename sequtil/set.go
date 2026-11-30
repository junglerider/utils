package sequtil

import "iter"

// indexSet records values and returns a stable insertion index.
type indexSet[T any] interface {
	find(T) (int, bool)
	add(T) (int, bool)
}

type keySet[T any, K comparable] struct {
	key     func(T) K
	indices map[K]int
	count   int
}

// find looks up a value by its key.
func (s *keySet[T, K]) find(v T) (int, bool) {
	i, ok := s.indices[s.key(v)]
	return i, ok
}

// add records a previously unseen key and reports whether it was already present.
func (s *keySet[T, K]) add(v T) (int, bool) {
	k := s.key(v)
	if i, ok := s.indices[k]; ok {
		return i, true
	}
	i := s.count
	s.indices[k] = i
	s.count++
	return i, false
}

type compareSet[T any] struct {
	equal  func(T, T) bool
	values []T
}

// find looks for an equal value in insertion order.
func (s *compareSet[T]) find(v T) (int, bool) {
	for i, existing := range s.values {
		if s.equal(v, existing) {
			return i, true
		}
	}
	return 0, false
}

// add records a previously unseen value and reports whether it was present.
func (s *compareSet[T]) add(v T) (int, bool) {
	if i, ok := s.find(v); ok {
		return i, true
	}
	s.values = append(s.values, v)
	return len(s.values) - 1, false
}

// keyed creates a set factory using Go equality on derived keys.
func keyed[T any, K comparable](key func(T) K) func() indexSet[T] {
	return func() indexSet[T] {
		return &keySet[T, K]{key: key, indices: make(map[K]int)}
	}
}

// compared creates a set factory using an equality predicate.
func compared[T any](equal func(T, T) bool) func() indexSet[T] {
	return func() indexSet[T] { return &compareSet[T]{equal: equal} }
}

// identity returns its argument.
func identity[T any](v T) T { return v }

// uniq yields the first value for each distinct key or comparator result.
func uniq[T any](seq iter.Seq[T], newSet func() indexSet[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		seen := newSet()
		for v := range seq {
			if _, found := seen.add(v); !found && !yield(v) {
				return
			}
		}
	}
}

// Uniq yields the first occurrence of each distinct value, using Go equality.
// It retains a set of encountered values.
func Uniq[T comparable](seq iter.Seq[T]) iter.Seq[T] {
	return UniqBy(seq, identity[T])
}

// UniqBy yields the first value for each key, using Go equality on keys.
// It retains a set of encountered keys.
func UniqBy[T any, K comparable](seq iter.Seq[T], key func(T) K) iter.Seq[T] {
	return uniq(seq, keyed(key))
}

// UniqWith yields the first value in each equivalence class according to equal.
// It retains encountered values and compares them sequentially.
func UniqWith[T any](seq iter.Seq[T], equal func(T, T) bool) iter.Seq[T] {
	return uniq(seq, compared(equal))
}

// concatenate yields each input sequence in turn.
func concatenate[T any](seqs []iter.Seq[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, seq := range seqs {
			for v := range seq {
				if !yield(v) {
					return
				}
			}
		}
	}
}

// Union yields distinct values from inputs in first-encounter order.
func Union[T comparable](seqs ...iter.Seq[T]) iter.Seq[T] {
	return Uniq(concatenate(seqs))
}

// UnionBy yields the first value for each key across the inputs.
func UnionBy[T any, K comparable](key func(T) K, seqs ...iter.Seq[T]) iter.Seq[T] {
	return UniqBy(concatenate(seqs), key)
}

// UnionWith yields the first value in each equivalence class across the inputs.
func UnionWith[T any](equal func(T, T) bool, seqs ...iter.Seq[T]) iter.Seq[T] {
	return UniqWith(concatenate(seqs), equal)
}

// difference yields values not present in the other inputs.
func difference[T any](seq iter.Seq[T], others []iter.Seq[T], newSet func() indexSet[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		excluded := newSet()
		for _, other := range others {
			for v := range other {
				excluded.add(v)
			}
		}
		for v := range seq {
			if _, found := excluded.find(v); !found && !yield(v) {
				return
			}
		}
	}
}

// Difference yields values from seq absent from all other inputs, preserving
// duplicates. It consumes all other inputs before reading seq.
func Difference[T comparable](seq iter.Seq[T], others ...iter.Seq[T]) iter.Seq[T] {
	return difference(seq, others, keyed(identity[T]))
}

// DifferenceBy is Difference comparing derived keys with Go equality.
func DifferenceBy[T any, K comparable](seq iter.Seq[T], key func(T) K, others ...iter.Seq[T]) iter.Seq[T] {
	return difference(seq, others, keyed(key))
}

// DifferenceWith is Difference using equal to compare values.
func DifferenceWith[T any](seq iter.Seq[T], equal func(T, T) bool, others ...iter.Seq[T]) iter.Seq[T] {
	return difference(seq, others, compared(equal))
}

// intersection yields distinct values that appear in every input.
func intersection[T any](seq iter.Seq[T], others []iter.Seq[T], newSet func() indexSet[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		sets := make([]indexSet[T], 0, len(others))
		for _, other := range others {
			set := newSet()
			for v := range other {
				set.add(v)
			}
			sets = append(sets, set)
		}
		seen := newSet()
		for v := range seq {
			if _, found := seen.add(v); found {
				continue
			}
			present := true
			for _, set := range sets {
				if _, found := set.find(v); !found {
					present = false
					break
				}
			}
			if present && !yield(v) {
				return
			}
		}
	}
}

// Intersection yields distinct values from seq present in every other input.
// It consumes all other inputs before reading seq.
func Intersection[T comparable](seq iter.Seq[T], others ...iter.Seq[T]) iter.Seq[T] {
	return intersection(seq, others, keyed(identity[T]))
}

// IntersectionBy is Intersection comparing derived keys with Go equality.
func IntersectionBy[T any, K comparable](seq iter.Seq[T], key func(T) K, others ...iter.Seq[T]) iter.Seq[T] {
	return intersection(seq, others, keyed(key))
}

// IntersectionWith is Intersection using equal to compare values.
func IntersectionWith[T any](seq iter.Seq[T], equal func(T, T) bool, others ...iter.Seq[T]) iter.Seq[T] {
	return intersection(seq, others, compared(equal))
}

// xor collects all inputs and yields values found in exactly one input.
func xor[T any](seqs []iter.Seq[T], newSet func() indexSet[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		global := newSet()
		var values []T
		var counts []int
		for _, seq := range seqs {
			local := newSet()
			for v := range seq {
				if _, found := local.add(v); found {
					continue
				}
				i, found := global.add(v)
				if !found {
					values = append(values, v)
					counts = append(counts, 0)
				}
				counts[i]++
			}
		}
		for i, v := range values {
			if counts[i] == 1 && !yield(v) {
				return
			}
		}
	}
}

// Xor yields distinct values present in exactly one input, in first-encounter
// order. It consumes all inputs before yielding.
func Xor[T comparable](seqs ...iter.Seq[T]) iter.Seq[T] {
	return xor(seqs, keyed(identity[T]))
}

// XorBy is Xor comparing derived keys with Go equality.
func XorBy[T any, K comparable](key func(T) K, seqs ...iter.Seq[T]) iter.Seq[T] {
	return xor(seqs, keyed(key))
}

// XorWith is Xor using equal to compare values.
func XorWith[T any](equal func(T, T) bool, seqs ...iter.Seq[T]) iter.Seq[T] {
	return xor(seqs, compared(equal))
}
