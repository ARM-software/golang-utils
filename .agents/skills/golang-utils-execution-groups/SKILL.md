---
name: golang-utils-execution-groups
description: Use utils/parallelisation execution groups to switch between sequential and concurrent execution, bound workers and control error reporting without rewriting tasks. Compare loops, errgroup and sync.WaitGroup.
metadata:
  scope: repo
  references: >-
    [Execution groups](https://github.com/ARM-software/golang-utils/blob/master/utils/parallelisation/group.go),
    [contextual groups](https://github.com/ARM-software/golang-utils/blob/master/utils/parallelisation/contextual.go),
    [errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup) and
    [sync.WaitGroup](https://pkg.go.dev/sync#WaitGroup).
---

# Write the tasks once and choose how to run them

Prefer an execution group when the same work may need different scheduling
or error handling. Write each task as a `func(context.Context) error`. Let
the caller choose the execution options. This keeps the task code independent
of goroutine management, worker limits and how failures are collected.

## Example: run independent checks

Suppose a command checks several independent configuration files. Run the
checks sequentially while diagnosing a failure, or use up to four workers
in CI. Both modes should report all validation failures.

```go
func runChecks(ctx context.Context, checks []parallelisation.ContextualFunc, mode parallelisation.StoreOption) error {
    group := parallelisation.NewContextualGroup(
        mode, parallelisation.ExecuteAll, parallelisation.JoinErrors,
    )
    group.RegisterFunction(checks...)
    return group.Execute(ctx)
}
```

Choose one call at the point where the execution policy is known:

```go
// Run in registration order.
return runChecks(ctx, checks, parallelisation.Sequential)
```

```go
// Run concurrently with up to four workers.
return runChecks(ctx, checks, parallelisation.Workers(4))
```

`Workers(4)` selects parallel execution itself. `Parallel` without a positive
worker limit allows as many workers as registered tasks. Choose a limit that
respects the capacity of the filesystem, service or connection pool.

## When is a group worth using?

| Alternative | When it fits | What an execution group adds |
| --- | --- | --- |
| `for` loop | A simple, fixed sequence with local control flow | Change the execution order or introduce concurrency without writing a second loop. |
| `sync.WaitGroup` | Wait for goroutines whose errors are handled elsewhere | Return task errors and limit workers without separate channels or counters. |
| `errgroup.WithContext` | Concurrent work with cancellation on the first error and an optional `SetLimit` | Reuse the same tasks for sequential execution, reverse order or collecting multiple failures. |

## Choose the failure policy separately

- Use `StopOnFirstError` when later work is unnecessary after a failure.
  In parallel mode this signals cancellation. Tasks already running must
  observe the supplied context; their side effects are not undone.
- Use `ExecuteAll` with `JoinErrors` when callers need every ordinary failure.
  Include a safe identifier in each task's error so callers can tell which
  check failed regardless of completion order.
- Keep dependent steps sequential. Use `SequentialInReverse` for cleanup
  that must undo acquisitions in reverse order.

Before switching to concurrent execution, check for dependencies and shared
writes. Pass the task's context to blocking calls. Test the same checks in
both modes, compare errors without assuming completion order and run the
race detector where supported.

References: [Execution groups](https://github.com/ARM-software/golang-utils/blob/master/utils/parallelisation/group.go),
[contextual groups](https://github.com/ARM-software/golang-utils/blob/master/utils/parallelisation/contextual.go),
[errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup) and
[sync.WaitGroup](https://pkg.go.dev/sync#WaitGroup).
