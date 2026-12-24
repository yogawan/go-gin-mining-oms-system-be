# CRUD and write semantics

Choose request and storage semantics with [data contracts](data-contracts.md); map conflicts with [errors and recovery](errors-recovery.md).

## Create and bulk import

Use pointers to models/slices when generated IDs are needed. Check the finisher error before consuming generated values. Pick `CreateInBatches`/`CreateBatchSize` using row width, parameter limits and transaction requirements; avoid one goroutine/query per row.

Creation may save associations and execute hooks. If relation creation is not intended, use a deliberate field selection or `Omit(clause.Associations)`. Creating from a map does not give the same hooks, association saving or primary-key backfill as creating a model. Do not switch representations solely for brevity.

Fields with database defaults need special care for false/zero values. A pointer to false can express a value that a plain false field with a default might not. Verify generated values after insertion if callers depend on them.

## Read

Use [queries](queries.md) for scoped filters, projection, empty results, joins, count, pagination and raw SQL. Use `Take`/`First` when a single row is intended instead of an unbounded `Find` into one struct.

## Patch versus replacement

A request DTO should distinguish omitted fields from explicitly supplied zero values. Map permitted fields individually; neither binding directly into a model nor passing an arbitrary request map is an authorization boundary.

```go
changes := map[string]any{}
if input.Enabled != nil { changes["enabled"] = *input.Enabled }
if input.Name != nil { changes["name"] = *input.Name }
if len(changes) == 0 { return nil } // Define empty-patch behavior explicitly.
result := db.WithContext(ctx).Model(&User{}).
    Where("id = ? AND tenant_id = ?", id, tenantID).
    Updates(changes)
return result.Error
```

This DTO pattern does not distinguish omitted from explicit JSON null with ordinary pointer decoding; use a presence-aware nullable wrapper if null-clearing is part of the API.

- Struct `Updates` omits zero values by default. Use explicit `Select` or an allowlisted map to include them.
- `Save` is full-field upsert behavior, not PATCH; an unsuccessful update can fall back to insert. Do not use it with `Model`.
- `UpdateColumn(s)` skips update hooks and automatic update-time tracking. Use only when that bypass is intended.
- Arithmetic increments belong in a trusted `gorm.Expr("balance + ?", delta)` or a conditional update, not an unprotected read/modify/write pair.
- Check `RowsAffected` when the contract requires an actual state transition. Generic no-op updates can have driver-specific affected-row behavior.

## Upsert and create-if-absent

Use a real unique constraint and an intentional `clause.OnConflict` policy. Name the conflict target where the dialect supports it; choose `DoNothing` or a small update set, rather than `UpdateAll` that might overwrite ownership/immutable fields. Dialects differ in how conflicts are targeted and how IDs/results are returned.

`FirstOrCreate` is not a substitute for a unique constraint under concurrency. Do not invent it in the Generics API. If duplicate insertion is an expected race, handle the database conflict and retrieve the authorized existing row if required.

## Delete and restore

A model containing `gorm.DeletedAt` uses scoped soft deletion. A normal query hides soft-deleted rows; raw SQL does not automatically add that filter. `Unscoped` reads include deleted rows and `Unscoped().Delete` can permanently delete them—use it only for an explicitly intended path, retaining access predicates.

A missing model primary key can turn deletion into a batch operation. Check the intended predicate/cardinality and keep global-write protection. Soft-delete restoration should clear the marker through a scoped unscoped update, account for uniqueness conflicts and any related records; restoring a parent does not automatically restore all children.

Association clearing, deleting join rows and deleting related entities are different operations. Read [associations](associations.md) before choosing cascade behavior.

Sources: [Create](https://gorm.io/docs/create.html), [Update](https://gorm.io/docs/update.html), [Delete](https://gorm.io/docs/delete.html).
