# Hooks, custom types and plugins

## Lifecycle hooks

Use the supported `func(*gorm.DB) error` signature and understand when the hook runs. Create/update hooks run within the operation's transaction when enabled; a hook error stops the operation and can roll it back. Query hooks do not imply a write transaction. Batch operations and model-versus-map operations can invoke hooks differently.

Use the hook's tx for database work. An after-save hook still occurs before transaction commit. Do not send email or make a remote payment there and assume rollback will undo it. Avoid recursively invoking the same operation on the same model from its hook without a deliberate guard/design.

Hooks should express lifecycle behavior, not conceal all application authorization. Raw SQL, map operations, `SkipHooks`, and `UpdateColumn(s)` may bypass relevant lifecycle behavior. Changing to one of these APIs changes semantics. Do not treat an empty model passed to a batch delete as if its hook had loaded every row's business fields.

## Custom field representation

Choose the smallest suitable mechanism:

- Built-in Go and `sql.Null*` types for ordinary fields.
- A maintained `gorm.io/datatypes` type for supported JSON/date/etc. needs; inspect its actual dialect and API support.
- `serializer:json` or an installed serializer when a Go field requires serialized storage. Serialization is not automatically encryption or a searchable JSON index.
- `sql.Scanner` and `driver.Valuer` for custom database round trips; `GormDataType`/`GormDBDataType` for deliberate logical/dialect type mapping.
- `GormValuerInterface` only when context-dependent values or SQL expressions are required. Keep SQL expression templates trusted and parameterize their values.

Test NULL, empty, malformed and valid data, including scan inputs the driver actually returns (`string`, `[]byte`, etc.). Do not retain driver-owned byte buffers without copying. Return conversion errors instead of silently replacing invalid stored data with zero values. Confirm migration types and generated-model types match runtime conversion.

## Callbacks and plugins

Use a model hook for model-specific behavior, a scope for query construction and a plugin/callback only for genuinely cross-cutting behavior. Register plugins/callbacks once during setup and handle errors. Name callbacks uniquely and deliberately choose ordering relative to default callbacks. Mutating shared callback registration during requests is not a request-local customization.

When modifying a plugin or GORM internals, inspect callback/statement lifecycles and dialect-specific tests in the target repository. Test multiple models and sessions, not just a single happy path. Any additional SQL, changed context, transaction bypass or global state introduced by a callback must be visible in the verification.

Sources: [Hooks](https://gorm.io/docs/hooks.html), [Custom types](https://gorm.io/docs/data_types.html), [Serializer](https://gorm.io/docs/serializer.html), [Plugins](https://gorm.io/docs/write_plugins.html), [Datatypes](https://github.com/go-gorm/datatypes).
