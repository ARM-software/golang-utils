---
name: golang-utils-context
description: Propagate Go contexts, coordinate cancellation and implement interruptible waits, polling and deadlines with utils/parallelisation.
metadata:
  scope: repo
  references: >-
    [context](https://pkg.go.dev/context),
    [cancellation stores](https://github.com/ARM-software/golang-utils/blob/master/utils/parallelisation/cancel_functions.go)
    and [waiting helpers](https://github.com/ARM-software/golang-utils/blob/master/utils/parallelisation/parallelisation.go).
---

# Give cancellation an owner

Accept `ctx context.Context` first. Pass it to every operation that can block.
Derive a timeout from the caller's context and release the timer on every
return path. If a constructor returns a running component, transfer cancellation
to its shutdown method rather than deferring cancellation in the constructor.

For one child, keep its cancel function beside the operation. For several
independently created children use `parallelisation.NewCancelFunctionsStore()`,
`RegisterCancelFunction` and `Cancel`. Register immediately after acquisition
so a later setup failure can unwind earlier work. Cancellation signals a stop;
wait for completion before releasing shared resources.

For polling, let the condition distinguish “not ready” from “failed”:

```go
return parallelisation.WaitUntil(ctx, func(ctx context.Context) (bool, error) {
    return worker.Ready(ctx)
}, interval)
```

For an early cancellation check in a common-error API, prefer
`if err := parallelisation.DetermineContextError(ctx); err != nil { return err }`
over returning `ctx.Err()` directly. This preserves a classified cancellation
cause supplied through `context.WithCancelCause`.

`SleepWithContext` returns no error. Check `DetermineContextError(ctx)` before
another attempt if the API uses common error classes. Preserve `ctx.Err()`
when callers depend on standard cancellation identities. Test cancellation
before entry and while blocked, using channels to establish when work started.

References: [context](https://pkg.go.dev/context),
[cancellation stores](https://github.com/ARM-software/golang-utils/blob/master/utils/parallelisation/cancel_functions.go)
and [waiting helpers](https://github.com/ARM-software/golang-utils/blob/master/utils/parallelisation/parallelisation.go).
