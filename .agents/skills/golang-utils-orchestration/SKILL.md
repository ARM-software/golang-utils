---
name: golang-utils-orchestration
description: Choose execution groups, bounded workers, ordered steps or compensating saga transactions in utils/parallelisation and utils/transaction.
metadata:
  scope: repo
  references: >-
    [execution groups](https://github.com/ARM-software/golang-utils/tree/master/utils/parallelisation)
    and [saga implementation](https://github.com/ARM-software/golang-utils/tree/master/utils/transaction/saga).
---

<!--
Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Specify the failure policy before choosing concurrency

List which steps depend on earlier output. Run dependent steps sequentially.
Use `parallelisation.BreakOnError` for a prerequisite chain and `ForEach`
when all actions should be attempted. Pass explicit execution options.
`BreakOnErrorOrEOF` treats EOF as completion; avoid it for truncated input.

For independent tasks that should all run, bound the workers and retain failures:

```go
group := parallelisation.NewContextualGroup(
    parallelisation.Parallel, parallelisation.Workers(4),
    parallelisation.ExecuteAll, parallelisation.JoinErrors,
)
group.RegisterFunction(tasks...)
return group.Execute(ctx)
```

Use `[]parallelisation.ContextualFunc` for `tasks`. Avoid shared append operations
inside callbacks. Give each worker its own output slot or synchronise writes.
Choose ordering or priority groups only when the order is part of the contract.

If completed actions need undoing, inspect `utils/transaction/saga` and its
`ITransactionStep` contract. `NewMinimalSaga` coordinates compensation, not
database isolation. Specify an idempotency key for retried effects. Test a
failure in the middle, which effects are compensated, a failing compensation,
and cancellation while work is outstanding.

References: [execution groups](https://github.com/ARM-software/golang-utils/tree/master/utils/parallelisation)
and [saga implementation](https://github.com/ARM-software/golang-utils/tree/master/utils/transaction/saga).
