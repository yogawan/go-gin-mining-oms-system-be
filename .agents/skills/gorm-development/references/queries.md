# Queries, security and performance

## Build safe queries

1. **Bind values; allowlist SQL structure.** Use `Where("email = ?", email)` and parameterized Raw SQL. Do not interpolate input into SQL. Placeholders do not validate table/column names, sort directions, joins or SQL fragments. Map external field/sort choices to fixed expressions or `clause.Column` / `clause.OrderByColumn` values. `gorm.Expr` also requires a trusted expression template.
2. **Keep access scope in every path.** Derive tenant/user identity from trusted application context. Preserve existing authorization for lists, lookups, counts, joins, preloads, subqueries and writes. Scopes are reusable query builders, not an unbypassable security boundary. Raw SQL does not automatically inherit ORM scope or soft-delete behavior.
3. **Group OR conditions.** Express `tenant_id = ? AND (status = ? OR owner_id = ?)` rather than allowing OR to escape the authorization filter. Do not remove filters when inputs are empty; define empty-set behavior explicitly.
4. **Account for zero values.** Struct conditions omit zero values by default. Use explicit predicates or a map when `false`, `0`, or an empty string is an intended filter. For `IS NULL`, use appropriate SQL/null-aware types, not `= NULL`.
5. **Avoid contaminated query state.** Start each operation from a clean root handle with `WithContext(ctx)`. Capture the returned query when conditionally chaining. Reuse query factories/scopes or documented session boundaries, not a mutable initialized query across requests/goroutines. Do not use `NewDB: true` to fix reuse without restoring mandatory filters.
6. **Handle errors and absence deliberately.** Traditional API uses the finisher's `.Error`; Generics returns errors directly. `First`/`Take` return `ErrRecordNotFound`; `Find` on a slice normally returns an empty slice. Do not assume a successful query found a row. Avoid reusing a destination with a populated primary key that could add an unintended predicate.
7. **Propagate context.** Carry the caller's context into every operation. Respect the project's timeout policy; do not replace request context with `context.Background()`. Close `Rows()` results and check iteration errors when streaming.

## Make reads efficient

- Select needed columns; avoid loading large JSON/blob or private fields just because the model has them. When preloading, retain the primary/foreign keys needed for association mapping.
- Bound interactive lists and validate page sizes; reject or cap excessive values. Negative `Limit` can remove a limit. Exports may intentionally scan all records, but should use bounded batches or streaming.
- Use deterministic ordering with a unique tie-breaker. Offset pagination is fine for small lists or random page access. For deep/sequential traversal, consider a keyset cursor whose predicate exactly matches its order. A cursor is not authorization and is not a snapshot under concurrent changes.
- Avoid queries inside row loops. Use explicit `Preload` or a bounded bulk query when appropriate. `Preload` issues separate queries; it does not guarantee one SQL statement. Bound association fan-out too.
- Join preload is appropriate for supported one-to-one relations. A has-many join can duplicate parent rows and break counts/pagination; do not replace every preload with a join.
- Avoid a separate total count unless required. Apply the same filters to counts and lists; avoid accidentally counting joined child rows or carrying pagination into count queries. Concurrent count/list calls need not see the same snapshot.
- Propose indexes from equality filters, range/order columns and data distribution. Treat index order as a candidate to verify with the target database, not a universal rule. Account for write and storage cost.
- Measure before enabling `PrepareStmt`, changing connection pools, forcing indexes, adding caching or disabling default write transactions. None is an automatic query optimization.

## When the query also writes

Read [CRUD](crud.md) for write semantics and [transactions](transactions.md) for atomicity and concurrent state changes.

## Verify the actual behavior

Read [query-patterns.md](query-patterns.md) for a bounded list, dynamic sorting, association loading and atomic update examples. Read [testing.md](testing.md) when changing access filters, pagination, performance or transactional behavior.

Use the smallest meaningful checks for the change:

- Compile against the project's actual API/version.
- Inspect placeholder SQL and separate bind variables using DryRun. Do not execute interpolated logger/ToSQL output, or log secrets while collecting evidence. DryRun does not prove query validity, authorization, performance or preload query count.
- Test relevant semantics: cross-tenant exclusion, empty results, zero values, rejected sort keys, cursor ties, association cardinality, state conflicts or rollback.
- For performance claims, report observed query counts and plans/latency with the database, dataset and limits. SQLite tests cannot validate PostgreSQL/MySQL lock behavior or performance.

Report what changed, why it preserves the intended semantics, what was verified, and remaining assumptions. Do not claim safety or speed from compilation alone.


Sources: [Query](https://gorm.io/docs/query.html), [Security](https://gorm.io/docs/security.html), [Chaining](https://gorm.io/docs/method_chaining.html), [Performance](https://gorm.io/docs/performance.html), [SQL builder](https://gorm.io/docs/sql_builder.html).
