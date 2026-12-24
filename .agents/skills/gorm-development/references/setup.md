# Setup and API selection

For an unfamiliar repository, first use [project discovery](project-discovery.md) to identify effective dependencies and configuration ownership.

## Connection lifecycle

- Select the actual driver (`gorm.io/driver/...`) and verify its options against the installed version. Keep DSNs and TLS credentials in the application's configuration mechanism; do not embed them in examples or logs.
- Initialize a root `*gorm.DB` per intended database/configuration, not per HTTP request. Handle `gorm.Open` failure. Obtain the underlying pool with `db.DB()` and handle its error; a transaction may not expose a `*sql.DB`.
- If readiness requires an explicit check, use `sqlDB.PingContext` with a bounded context. Decide whether database unavailability should block startup using the existing service policy.
- Close a pool at its owner's shutdown, not at the end of a request or repository method. Set pool limits against database capacity across all replicas/instances; pool size is not a fixed best-practice number.
- Inspect naming strategy, logger, `TranslateError`, default transactions and installed plugins before adding conflicting configuration.

## Select an API deliberately

| Surface | Use and error shape |
| --- | --- |
| Traditional | `db.WithContext(ctx).Where(...).First(&value).Error`; preserve existing code conventions. |
| Generics (GORM >= v1.30.0) | `gorm.G[User](db).Where(...).First(ctx)` returns `(User, error)`; use signatures from the pinned module. |
| Gen / CLI | Use the actual generated methods; change generator inputs rather than manually editing generated output. See [typed APIs](typed-apis.md). |

Traditional and Generics can coexist. Do not invent a `.Error` field on a generic result or use generic methods absent in the installed release.

## Context, errors and reusable sessions

```go
user, err := gorm.G[User](db).
    Where("id = ? AND tenant_id = ?", id, tenantID).
    First(ctx)
if errors.Is(err, gorm.ErrRecordNotFound) {
    // Translate to the application's not-found behavior.
}
// Handle every other err before using user.
```

`Find` normally does not report absence as `ErrRecordNotFound`. Preserve wrapped errors with `%w` when useful. If `TranslateError` is enabled and supported, use `errors.Is` with GORM errors such as duplicate-key/foreign-key violations; otherwise inspect the driver's structured error, not message substring matching. Do not expose SQL/DSNs to API clients.

Start independent operations from the root with `WithContext`, or use the documented `Session` reuse pattern. Chained initialized Traditional handles can accumulate conditions. Capture returned query values in conditional branches. `Session(NewDB: true)` clears conditions; it is not a safe shortcut for fixing scoped-query reuse.

Sources: [Connecting](https://gorm.io/docs/connecting_to_the_database.html), [Configuration](https://gorm.io/docs/gorm_config.html), [sql.DB](https://gorm.io/docs/generic_interface.html), [Context](https://gorm.io/docs/context.html), [Errors](https://gorm.io/docs/error_handling.html), [Sessions](https://gorm.io/docs/session.html).
