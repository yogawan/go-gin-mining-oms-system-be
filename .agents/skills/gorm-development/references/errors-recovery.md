# Errors, retries and uncertain outcomes

Map persistence outcomes to the application's contract. Preserve internal causes for diagnostics without returning SQL, credentials or existence of another tenant's row to a caller.

| Outcome | Interpretation | Response/recovery |
| --- | --- | --- |
| Single-row not found | No authorized matching row, not necessarily no physical row | Intended not-found/conflict behavior; avoid an unscoped existence probe that leaks ownership |
| Empty Find result | Query succeeded with zero returned rows | Return the intended empty collection, not a fabricated database failure |
| Duplicate unique key | Existing business identity or concurrent collision | Classify by the actual constraint and operation; repeat result only if ownership and request identity match |
| Foreign key/check failure | Invalid reference/invariant, or conflicting concurrent change | Translate deliberately; retry is not a universal fix |
| Conditional update affects zero rows | Expected state/version/identity did not match | Defined conflict/no-op outcome; do not broaden WHERE to force success |
| Classified deadlock/serialization failure | Transaction may be safely replayable after abort | Bounded whole-transaction retry only when replay-safe; reread and recompute |
| Context canceled/deadline exceeded | Request stopped or budget exhausted | Stop work; do not retry using Background to bypass the caller's deadline |
| Connection loss around commit | Outcome may be unknown depending on failure stage | Reconcile using a durable operation identity; do not assume rollback or issue a fresh non-idempotent write |

## Classify without brittle text matching

Use `errors.Is` for wrapped GORM sentinel errors. With supported `TranslateError`, duplicate/FK errors can map to GORM errors. Otherwise use `errors.As` to inspect the driver's structured code/constraint. Inspect driver behavior where details matter; translation may not preserve every native diagnostic field.

For PostgreSQL, SQLSTATE `40001` identifies serialization failure and `40P01` deadlock. The retry unit includes all reads and decisions within the transaction. Other databases use other codes and rollback rules; do not reuse a PostgreSQL classifier for MySQL or SQLite. A duplicate key is commonly a persistent conflict, not a reason for indiscriminate retry.

## Decide whether retry is safe

All of these must hold: the failure is classified, the prior attempt's outcome permits replay, the whole operation is replay-safe, and attempts fit the caller's budget. Use bounded attempts and context-aware backoff/jitter per project policy. Do not retry validation errors, permissions, malformed SQL or every non-nil error. Keep external effects outside retryable transactions.

## Idempotency and reconciliation

For a non-idempotent operation that needs safe retries, use a stable operation key scoped to its owner and enforce uniqueness. Store/check request identity so a reused key with a different payload is a conflict. Persist the business change and recoverable result together where possible. Concurrent attempts must converge via a constraint/transaction, not just a pre-read.

If commit outcome is unknown, resolve the stored result through the appropriate consistent source before choosing another action. Absence on a lagging replica is not evidence of failure. A pending/uncertain result may be more honest than reporting success or failure prematurely.

For external delivery, persist an outbox event with the business transaction and make consumers idempotent. This is an application architecture choice when the requirement warrants it, not a required addition to every CRUD method.

Sources: [GORM errors](https://gorm.io/docs/error_handling.html), [Transactions](https://gorm.io/docs/transactions.html), [PostgreSQL serialization failure handling](https://www.postgresql.org/docs/current/mvcc-serialization-failure-handling.html).
