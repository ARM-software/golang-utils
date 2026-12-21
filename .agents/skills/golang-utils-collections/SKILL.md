---
name: golang-utils-collections
description: Choose collection helpers for transformations, lookups, grouping and duplicates, or use the pagination module to traverse paged API results and streams.
metadata:
  scope: repo
  references: >-
    [collection helpers](https://github.com/ARM-software/golang-utils/tree/master/utils/collection),
    [set operations](https://github.com/ARM-software/golang-utils/blob/master/utils/collection/set.go),
    [parallelisation](https://github.com/ARM-software/golang-utils/tree/master/utils/parallelisation)
    and [Go iterators](https://pkg.go.dev/iter).
---

# Select a helper by the operation

For a paged API, use the separate `utils/collection/pagination` module.
Use `p, err := pagination.NewCollectionPaginator(ctx, fetchFirstPage)`
when the first fetch returns `pagination.IPage` and an error. Check `err`
before using `p`. For a stream with future pages, use `NewStreamPaginator`.
See [the paginator tests](https://github.com/ARM-software/golang-utils/blob/master/utils/collection/pagination/paginationtest/pagination_test.go)
for both patterns. Keep `paginationtest` fixtures in tests.

Prefer a named helper when it makes the intent clear at a glance. In a long
loop, it is easy to miss a `continue` that skips a check, a `break` that
leaves items unprocessed or a `return` that exits the enclosing function.
`Filter` makes the selection rule explicit, `Map` produces one result per
item and `ForEach` performs an action that cannot fail.

Compose small operations by naming their intermediate results. For example,
you can read the following steps in order: extract names, remove duplicates
and identify missing requirements. Each step can be tested independently.

```go
names := collection.Map(records, func(r Record) string { return r.Name })
distinct := collection.UniqueEntries(names)
missing := collection.Difference(required, distinct)
```

Keep a direct loop when several exit conditions or shared state are clearer
there than in a chain of callbacks.

Apply the same rule in test code and fixture builders. Before adding a loop,
check for a helper that already expresses the operation:

- Apply an ordered slice of options with `collection.ForEach`. Use
  `collection.ForEachValues` for a short list of explicit values.
- Use `collection.GroupBy` to collect paths by parent directory before
  checking the number of children. This keeps grouping separate from the
  assertions and avoids a hand-written map accumulation loop.
- For fallible actions, decide first whether to stop or collect errors.
  A `return` in a `ForEach` callback only ends that callback.

## Choose how failures are reported

Return errors from the callback and check the helper's error. Choose the
helper according to whether later items should still be processed:

- `collection.Each` and `EachSlice` stop on the first error but treat EOF as
  successful termination. Use `Enumerate` when the index is part of the
  diagnostic and every error must be returned, including EOF.
- `collection.MapWithError` stops at the first failed conversion. Check the
  error before using the result: the slice may be only partly populated.
- `collection.ForAll` continues after ordinary failures and reports them
  together with the corresponding item values. `commonerrors.ErrEOF` stops
  iteration. Avoid passing sensitive values directly because they can appear
  in the error message.

## Run independent work concurrently

If items can be processed independently and concurrency is useful, use
`utils/parallelisation`. Pass the caller's context and a bounded worker count
to `parallelisation.Map`. Choose `parallelisation.OrderedMap` when results
must match input order. Keep callbacks free of unsynchronised shared writes.

## Check ordering and iteration

Use `UniqueBy` when identity comes from a field rather than the whole object.
Distinguish directional `Difference` from `SymmetricDifference`. Check the
documented ordering and duplicate behaviour before using a result for
serialisation. Sort explicitly if the output must be reproducible.

For `iter.Seq` inputs look at `MapSequence`, `FilterSequence`, `ForAllSequence`
and `Unique`. Check whether the selected helper materialises its output.
When implementing a sequence, stop when `yield` returns false. Test an empty
input, repeated keys, early termination and the first failed conversion.

References: [collection helpers](https://github.com/ARM-software/golang-utils/tree/master/utils/collection),
[set operations](https://github.com/ARM-software/golang-utils/blob/master/utils/collection/set.go),
[parallelisation](https://github.com/ARM-software/golang-utils/tree/master/utils/parallelisation)
and [Go iterators](https://pkg.go.dev/iter).
