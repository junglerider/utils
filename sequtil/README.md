# sequtil

`github.com/junglerider/utils/sequtil` provides generic operations on `iter.Seq` and `iter.Seq2`.

| Function | Description |
| --- | --- |
| `Map` | Transform each value. |
| `Filter` | Keep values matching a predicate. |
| `FlatMap` | Transform each value into a sequence and flatten one level. |
| `Reduce` | Accumulate values from left to right with an initial value. |
| `ReduceRight` | Accumulate slice values from right to left with an initial value. |
| `CountBy` | Count values by derived key. |
| `GroupBy` | Group values by derived key. |
| `KeyBy` | Index values by derived key; the last value wins. |
| `Partition` | Split values into matching and nonmatching slices. |
| `Uniq`, `UniqBy`, `UniqWith` | Yield the first value for each distinct value or key. |
| `Union`, `UnionBy`, `UnionWith` | Yield distinct values across inputs. |
| `Difference`, `DifferenceBy`, `DifferenceWith` | Yield first-input values absent from the other inputs, retaining duplicates. |
| `Intersection`, `IntersectionBy`, `IntersectionWith` | Yield distinct first-input values present in all inputs. |
| `Xor`, `XorBy`, `XorWith` | Yield distinct values present in exactly one input. |
| `Zip` | Pair values from two sequences, stopping at the shorter input. |
| `ZipWith` | Combine corresponding values from two sequences with a function. |
| `Unzip` | Collect a sequence of pairs into two slices. |
| `UnzipWith` | Collect pairs and apply a function to each resulting slice. |
| `ZipObject` | Collect key-value pairs into a map; the last value wins. |
| `PullAt` | Return selected slice values and a copy with their positions removed. |

Sequence-producing functions are lazy and stop when their consumer stops. Repeatability depends on their inputs; single-use inputs remain single-use. Set operations preserve first-encounter order. `Uniq` and `Union` retain encountered keys. `Difference` and `Intersection` consume and index all other inputs before reading the first; `Xor` consumes all inputs before yielding. Those inputs must be finite.

The basic set functions use Go equality. `By` variants use comparable keys; `With` variants use an equality predicate defining an equivalence relation. Key functions should be stable. Go equality treats NaN values as unequal, unlike Lodash. An interface key with an uncomparable dynamic value panics. Comparator variants may take quadratic time. Map iteration order is unspecified.

Deep flattening and nested path-based `zipObjectDeep` are not included: they require a representation of heterogeneous nested data beyond typed sequences.

Examples are independent snippets inside a function, with imports `iter`, `slices`, `strings`, and `github.com/junglerider/utils/sequtil`, and the following shared setup:

```go
ints := func(v ...int) iter.Seq[int] { return slices.Values(v) }
words := func(v ...string) iter.Seq[string] { return slices.Values(v) }
_, _ = ints, words
```

## Map

Lazily applies a function to each value.

```go
slices.Collect(sequtil.Map(ints(1, 2), func(v int) int { return v * 2 })) // []int{2, 4}
```

## Filter

Lazily retains values matching a predicate.

```go
slices.Collect(sequtil.Filter(ints(1, 2, 3), func(v int) bool { return v%2 == 1 })) // []int{1, 3}
```

## FlatMap

Applies a function that returns a sequence, yielding each result sequence in order.

```go
slices.Collect(sequtil.FlatMap(ints(1, 2), func(v int) iter.Seq[int] { return ints(v, -v) })) // []int{1, -1, 2, -2}
```

## Reduce

Accumulates values from left to right, starting with the supplied initial value.

```go
sequtil.Reduce(ints(1, 2, 3), 10, func(acc, v int) int { return acc + v }) // 16
```

## ReduceRight

Accumulates slice values from right to left, starting with the supplied initial value.

```go
sequtil.ReduceRight([]string{"a", "b"}, "", func(acc, v string) string { return acc + v }) // "ba"
```

## CountBy

Counts values by a derived comparable key.

```go
sequtil.CountBy(words("ant", "bee", "cat"), func(s string) int { return len(s) }) // map[int]int{3: 3}
```

## GroupBy

Groups values by a derived key, preserving encounter order within each group.

```go
sequtil.GroupBy(words("ant", "bee", "a"), func(s string) int { return len(s) }) // map[int][]string{3: {"ant", "bee"}, 1: {"a"}}
```

## KeyBy

Indexes values by key; the last value for each key wins.

```go
sequtil.KeyBy(words("ant", "bee"), func(s string) int { return len(s) }) // map[int]string{3: "bee"}
```

## Partition

Collects matching and nonmatching values into separate slices, preserving order.

```go
yes, no := sequtil.Partition(ints(1, 2, 3), func(v int) bool { return v%2 == 0 })
_, _ = yes, no // []int{2}, []int{1, 3}
```

## Uniq

Yields the first occurrence of each value using Go equality.

```go
slices.Collect(sequtil.Uniq(ints(2, 1, 2))) // []int{2, 1}
```

## UniqBy

Yields the first value for each derived key.

```go
slices.Collect(sequtil.UniqBy(words("Ada", "ada", "Bo"), strings.ToLower)) // []string{"Ada", "Bo"}
```

## UniqWith

Yields the first value in each equivalence class according to the supplied predicate.

```go
slices.Collect(sequtil.UniqWith(words("Ada", "ada", "Bo"), strings.EqualFold)) // []string{"Ada", "Bo"}
```

## Union

Yields distinct values across inputs in first-encounter order.

```go
slices.Collect(sequtil.Union(ints(2, 1), ints(2, 3))) // []int{2, 1, 3}
```

## UnionBy

Yields the first value for each key across the inputs.

```go
slices.Collect(sequtil.UnionBy(strings.ToLower, words("Ada"), words("ada", "Bo"))) // []string{"Ada", "Bo"}
```

## UnionWith

Yields the first value in each comparator-defined equivalence class across the inputs.

```go
slices.Collect(sequtil.UnionWith(strings.EqualFold, words("Ada"), words("ada", "Bo"))) // []string{"Ada", "Bo"}
```

## Difference

Yields first-input values absent from all other inputs, retaining duplicates.

```go
slices.Collect(sequtil.Difference(ints(2, 1, 2), ints(1))) // []int{2, 2}
```

## DifferenceBy

Yields first-input values whose derived keys are absent from the other inputs.

```go
slices.Collect(sequtil.DifferenceBy(words("Ada", "Bo"), strings.ToLower, words("ada"))) // []string{"Bo"}
```

## DifferenceWith

Yields first-input values with no comparator-equivalent value in the other inputs.

```go
slices.Collect(sequtil.DifferenceWith(words("Ada", "Bo"), strings.EqualFold, words("ada"))) // []string{"Bo"}
```

## Intersection

Yields distinct first-input values present in every other input.

```go
slices.Collect(sequtil.Intersection(ints(2, 1, 2), ints(2, 3))) // []int{2}
```

## IntersectionBy

Yields distinct first-input values whose derived keys occur in every other input.

```go
slices.Collect(sequtil.IntersectionBy(words("Ada", "Bo"), strings.ToLower, words("ada"))) // []string{"Ada"}
```

## IntersectionWith

Yields distinct first-input values with a comparator-equivalent value in every other input.

```go
slices.Collect(sequtil.IntersectionWith(words("Ada", "Bo"), strings.EqualFold, words("ada"))) // []string{"Ada"}
```

## Xor

Yields distinct values appearing in exactly one input, not parity-based membership across inputs.

```go
slices.Collect(sequtil.Xor(ints(1, 2), ints(2, 3), ints(2, 4))) // []int{1, 3, 4}
```

## XorBy

Yields the first values whose derived keys occur in exactly one input.

```go
slices.Collect(sequtil.XorBy(strings.ToLower, words("Ada", "Bo"), words("ada", "Cy"))) // []string{"Bo", "Cy"}
```

## XorWith

Yields the first values in comparator-defined equivalence classes present in exactly one input.

```go
slices.Collect(sequtil.XorWith(strings.EqualFold, words("Ada", "Bo"), words("ada", "Cy"))) // []string{"Bo", "Cy"}
```

## Zip

Pairs values from two sequences and stops at the shorter input. If the second input ends first, one extra first-input value may be consumed.

```go
first, second := sequtil.Unzip(sequtil.Zip(words("a", "b"), ints(1)))
_, _ = first, second // []string{"a"}, []int{1}
```

## ZipWith

Combines corresponding values using a function and stops at the shorter input. It may consume one extra first-input value when the second ends first.

```go
slices.Collect(sequtil.ZipWith(ints(1, 2), ints(10), func(a, b int) int { return a + b })) // []int{11}
```

## Unzip

Collects a sequence of pairs into two corresponding slices. Empty slices may be nil.

```go
first, second := sequtil.Unzip(sequtil.Zip(words("a", "b"), ints(1, 2)))
_, _ = first, second // []string{"a", "b"}, []int{1, 2}
```

## UnzipWith

Collects pairs into two slices, then applies one function to each slice; unlike Lodash, it does not use a variadic iteratee.

```go
first, second := sequtil.UnzipWith(sequtil.Zip(words("a", "b"), ints(1, 2)), func(v []string) int { return len(v) }, func(v []int) int { return v[0] + v[1] })
_, _ = first, second // 2, 3
```

## ZipObject

Collects key-value pairs into a map; later values replace earlier values for the same key.

```go
sequtil.ZipObject(sequtil.Zip(words("a", "b", "a"), ints(1, 2, 3))) // map[string]int{"a": 3, "b": 2}
```

## PullAt

Returns selected values and a copy with their positions removed. Duplicate indices repeat in the selected values but are removed once; an invalid index panics.

```go
removed, remaining := sequtil.PullAt([]int{1, 2, 3}, 2, 0, 2)
_, _ = removed, remaining // []int{3, 1, 3}, []int{2}
```
