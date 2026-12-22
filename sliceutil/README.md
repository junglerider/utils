# sliceutil

`github.com/junglerider/utils/sliceutil` provides eager slice-based counterparts to the `sequtil` functions.

| Function or type | Description |
| --- | --- |
| `Map`, `Filter`, `FlatMap` | Transform, select, or transform and concatenate slice values. |
| `Reduce`, `ReduceRight` | Accumulate values from the left or right with an initial value. |
| `CountBy`, `GroupBy`, `KeyBy` | Count, group, or index values by a derived key. |
| `Partition` | Split values into matching and nonmatching slices. |
| `Uniq`, `UniqBy`, `UniqWith` | Return the first value for each distinct value or key. |
| `Union`, `UnionBy`, `UnionWith` | Return distinct values across inputs. |
| `Difference`, `DifferenceBy`, `DifferenceWith` | Return first-input values absent from the other inputs, retaining duplicates. |
| `Intersection`, `IntersectionBy`, `IntersectionWith` | Return distinct first-input values present in all inputs. |
| `Xor`, `XorBy`, `XorWith` | Return distinct values present in exactly one input. |
| `Pair[A, B]` | Hold corresponding `First` and `Second` values. |
| `Zip`, `ZipWith` | Pair or combine corresponding values, stopping at the shorter input. |
| `Unzip`, `UnzipWith` | Split pairs into slices, optionally applying a function to each. |
| `ZipObject` | Build a map from keys and values, stopping at the shorter input; the last value for a key wins. |
| `PullAt` | Return selected slice values and a copy with their positions removed. |

Inputs are not modified; returned slices contain shallow copies and are nil when no values are produced. Referenced data can still be shared. Returned maps are non-nil and their iteration order is unspecified.

Set operations retain first-encounter order and use Go equality. `By` variants use comparable keys; `With` variants use an equality predicate defining an equivalence relation. Keys must be stable, and comparator variants may take quadratic time. Go equality treats NaN values as unequal, unlike Lodash. An interface key with an uncomparable dynamic value panics.

Examples are independent snippets inside a function, assuming imports of `strings` and `github.com/junglerider/utils/sliceutil`.

## Map

Applies a function to each value, returning a new slice.

```go
sliceutil.Map([]int{1, 2}, func(v int) int { return v * 2 }) // []int{2, 4}
```

## Filter

Returns values matching a predicate.

```go
sliceutil.Filter([]int{1, 2, 3}, func(v int) bool { return v%2 == 1 }) // []int{1, 3}
```

## FlatMap

Applies a function returning a slice to each value and concatenates the results.

```go
sliceutil.FlatMap([]int{1, 2}, func(v int) []int { return []int{v, -v} }) // []int{1, -1, 2, -2}
```

## Reduce

Accumulates values from left to right, starting with the supplied initial value.

```go
sliceutil.Reduce([]int{1, 2, 3}, 10, func(acc, v int) int { return acc + v }) // 16
```

## ReduceRight

Accumulates values from right to left, starting with the supplied initial value.

```go
sliceutil.ReduceRight([]string{"a", "b"}, "", func(acc, v string) string { return acc + v }) // "ba"
```

## CountBy

Counts values by a derived comparable key.

```go
sliceutil.CountBy([]string{"ant", "bee", "cat"}, func(s string) int { return len(s) }) // map[int]int{3: 3}
```

## GroupBy

Groups values by a derived key, preserving input order within each group.

```go
sliceutil.GroupBy([]string{"ant", "bee", "a"}, func(s string) int { return len(s) }) // map[int][]string{3: {"ant", "bee"}, 1: {"a"}}
```

## KeyBy

Indexes values by key; the last value for each key wins.

```go
sliceutil.KeyBy([]string{"ant", "bee"}, func(s string) int { return len(s) }) // map[int]string{3: "bee"}
```

## Partition

Returns matching and nonmatching values in separate slices, preserving order.

```go
yes, no := sliceutil.Partition([]int{1, 2, 3}, func(v int) bool { return v%2 == 0 })
_, _ = yes, no // []int{2}, []int{1, 3}
```

## Uniq

Returns the first occurrence of each value using Go equality.

```go
sliceutil.Uniq([]int{2, 1, 2}) // []int{2, 1}
```

## UniqBy

Returns the first value for each derived key.

```go
sliceutil.UniqBy([]string{"Ada", "ada", "Bo"}, strings.ToLower) // []string{"Ada", "Bo"}
```

## UniqWith

Returns the first value in each equivalence class according to the supplied predicate.

```go
sliceutil.UniqWith([]string{"Ada", "ada", "Bo"}, strings.EqualFold) // []string{"Ada", "Bo"}
```

## Union

Returns distinct values across inputs in first-encounter order.

```go
sliceutil.Union([]int{2, 1}, []int{2, 3}) // []int{2, 1, 3}
```

## UnionBy

Returns the first value for each key across the inputs.

```go
sliceutil.UnionBy(strings.ToLower, []string{"Ada"}, []string{"ada", "Bo"}) // []string{"Ada", "Bo"}
```

## UnionWith

Returns the first value in each comparator-defined equivalence class across the inputs.

```go
sliceutil.UnionWith(strings.EqualFold, []string{"Ada"}, []string{"ada", "Bo"}) // []string{"Ada", "Bo"}
```

## Difference

Returns first-input values absent from all other inputs, retaining duplicates.

```go
sliceutil.Difference([]int{2, 1, 2}, []int{1}) // []int{2, 2}
```

## DifferenceBy

Returns first-input values whose derived keys are absent from the other inputs.

```go
sliceutil.DifferenceBy([]string{"Ada", "Bo"}, strings.ToLower, []string{"ada"}) // []string{"Bo"}
```

## DifferenceWith

Returns first-input values with no comparator-equivalent value in the other inputs.

```go
sliceutil.DifferenceWith([]string{"Ada", "Bo"}, strings.EqualFold, []string{"ada"}) // []string{"Bo"}
```

## Intersection

Returns distinct first-input values present in every other input.

```go
sliceutil.Intersection([]int{2, 1, 2}, []int{2, 3}) // []int{2}
```

## IntersectionBy

Returns distinct first-input values whose derived keys occur in every other input.

```go
sliceutil.IntersectionBy([]string{"Ada", "Bo"}, strings.ToLower, []string{"ada"}) // []string{"Ada"}
```

## IntersectionWith

Returns distinct first-input values with a comparator-equivalent value in every other input.

```go
sliceutil.IntersectionWith([]string{"Ada", "Bo"}, strings.EqualFold, []string{"ada"}) // []string{"Ada"}
```

## Xor

Returns distinct values appearing in exactly one input, not parity-based membership across inputs.

```go
sliceutil.Xor([]int{1, 2}, []int{2, 3}, []int{2, 4}) // []int{1, 3, 4}
```

## XorBy

Returns the first values whose derived keys occur in exactly one input.

```go
sliceutil.XorBy(strings.ToLower, []string{"Ada", "Bo"}, []string{"ada", "Cy"}) // []string{"Bo", "Cy"}
```

## XorWith

Returns the first values in comparator-defined equivalence classes present in exactly one input.

```go
sliceutil.XorWith(strings.EqualFold, []string{"Ada", "Bo"}, []string{"ada", "Cy"}) // []string{"Bo", "Cy"}
```

## Zip

Pairs values from two slices using `Pair[A, B]`, stopping at the shorter input.

```go
sliceutil.Zip([]string{"a", "b"}, []int{1}) // []sliceutil.Pair[string, int]{{First: "a", Second: 1}}
```

## ZipWith

Combines corresponding values using a function and stops at the shorter input.

```go
sliceutil.ZipWith([]int{1, 2}, []int{10}, func(a, b int) int { return a + b }) // []int{11}
```

## Unzip

Splits pairs into two corresponding slices.

```go
first, second := sliceutil.Unzip([]sliceutil.Pair[string, int]{{First: "a", Second: 1}, {First: "b", Second: 2}})
_, _ = first, second // []string{"a", "b"}, []int{1, 2}
```

## UnzipWith

Splits pairs into two slices, then applies one function to each slice.

```go
first, second := sliceutil.UnzipWith([]sliceutil.Pair[string, int]{{First: "a", Second: 1}, {First: "b", Second: 2}}, func(v []string) int { return len(v) }, func(v []int) int { return v[0] + v[1] })
_, _ = first, second // 2, 3
```

## ZipObject

Builds a map from corresponding keys and values, stopping at the shorter input. Later values replace earlier values for the same key.

```go
sliceutil.ZipObject([]string{"a", "b", "a"}, []int{1, 2, 3}) // map[string]int{"a": 3, "b": 2}
```

## PullAt

Returns selected values and a copy with their positions removed. Duplicate indices repeat in the selected values but are removed once; an invalid index panics.

```go
removed, remaining := sliceutil.PullAt([]int{1, 2, 3}, 2, 0, 2)
_, _ = removed, remaining // []int{3, 1, 3}, []int{2}
```
