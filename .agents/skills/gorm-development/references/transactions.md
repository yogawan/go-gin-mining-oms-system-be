# Transactions and concurrency

## Define the invariant

Identify what must succeed/fail together and what concurrent writers may do. A transaction provides atomicity; its isolation level and operation design determine which races remain possible. A database transaction does not cover remote API calls or multiple independent databases.

```go
err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
    if err := updateAccount(ctx, tx); err != nil { return err }
    if err := insertLedger(ctx, tx); err != nil { return err }
    return nil
})
```

Every helper must use tx. Check the returned error, including commit failure. Avoid external calls, unbounded loops or goroutine work that can outlive the callback. Use an outbox or the application's delivery mechanism for reliable external effects; `AfterCreate` is not an after-commit notification.

Manual transactions require Begin/Commit error handling, rollback on failure and appropriate panic handling. Prefer the callback unless the lifetime cannot be expressed that way. Nested `Transaction` uses savepoints where supported; an inner success is not an independently durable commit. Check custom settings that disable nesting.

## Choose concurrency control

- A one-row transition often needs only a conditional UPDATE: include expected state/version in WHERE, then inspect affected rows. See [query patterns](query-patterns.md).
- For optimistic concurrency, include the read version and increment it atomically. Retry or report conflict according to the application's operation semantics. An installed optimistic-lock plugin has its own zero-version and bypass behaviors—verify them.
- For a multi-step read/check/write, a supported row lock inside a transaction can serialize access to existing rows. Use `clause.Locking` with the actual dialect; keep a consistent lock order to reduce deadlocks.
- A row lock does not automatically protect a nonexistent row or arbitrary cross-row predicate. Use uniqueness, appropriate isolation, range-lock behavior or another deliberate invariant mechanism.
- `SKIP LOCKED` intentionally omits locked rows; it can suit competing work consumers but is not a transparent replacement for normal user reads. `NOWAIT` changes failure behavior.

For classification, whole-transaction retry and uncertain commit outcomes, use [errors and recovery](errors-recovery.md).

Read-after-write with replicas requires deliberate source routing; select the resolver before beginning a transaction. One transaction does not transparently switch between source and replica.

Sources: [Transactions](https://gorm.io/docs/transactions.html), [Locking](https://gorm.io/docs/advanced_query.html), [DBResolver](https://gorm.io/docs/dbresolver.html), [Optimistic lock](https://github.com/go-gorm/optimisticlock).
