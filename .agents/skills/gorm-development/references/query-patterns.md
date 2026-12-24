# Query patterns

Examples use the Traditional API. Adapt model/table names, trusted identity, timeouts and database behavior to the application. Page limits below are example product limits, not GORM requirements.

## Bounded, scoped keyset pagination

Assume `orders.id` is a positive integer primary key and ascending ID is the desired order. `tenantID` comes from authenticated server-side context, not a request-controlled tenant selector. Validate a decoded cursor's type/range; retain the same filter set between pages.

```go
type OrderRow struct {
    ID int64
    Status string
}

func ListOrders(ctx context.Context, db *gorm.DB,
    tenantID, afterID int64, pageSize int,
) ([]OrderRow, error) {
    if tenantID <= 0 || afterID < 0 || pageSize < 1 || pageSize > 100 {
        return nil, errors.New("invalid list parameters")
    }
    rows := make([]OrderRow, 0)
    err := db.WithContext(ctx).Model(&Order{}).
        Select("id", "status").
        Where("tenant_id = ? AND id > ?", tenantID, afterID).
        Order("id ASC").Limit(pageSize).
        Find(&rows).Error
    return rows, err
}
```

For descending `(created_at, id)` ordering, use both columns in the cursor and predicate:

```go
q = q.Where(
    "created_at < ? OR (created_at = ? AND id < ?)",
    cursorTime, cursorTime, cursorID,
).Order("created_at DESC").Order("id DESC")
```

Keep this grouped under the access predicate in the generated SQL. Preserve database timestamp precision; define null ordering if the sort field is nullable. Do not reuse an ID-only cursor after changing the sort. With concurrent modifications, keyset traversal is not a fixed snapshot.

## Dynamic sorting without accepting SQL

```go
sorts := map[string]clause.OrderByColumn{
    "newest": {Column: clause.Column{Name: "created_at"}, Desc: true},
    "oldest": {Column: clause.Column{Name: "created_at"}, Desc: false},
}
order, ok := sorts[requestedSort]
if !ok {
    return errors.New("unsupported sort")
}
q = q.Order(order).Order(clause.OrderByColumn{
    Column: clause.Column{Name: "id"}, Desc: order.Desc,
})
```

Column names come from the fixed map, never directly from input. Returning an error is preferable to silently changing a requested sort. The caller must build a matching cursor or use an explicitly bounded offset strategy.

## Include false in a filter

```go
q = q.Where("enabled = ?", false)
// A struct condition such as Where(User{Enabled: false}) would omit it.
```

## Load an association without an N+1 loop

```go
err := db.WithContext(ctx).
    Where("tenant_id = ?", tenantID).
    Order("id ASC").Limit(50).
    Preload("Items", func(q *gorm.DB) *gorm.DB {
        return q.Where("tenant_id = ?", tenantID).
            Select("id", "order_id", "tenant_id", "sku")
    }).Find(&orders).Error
```

This assumes `Order.Items` is configured using `Item.OrderID`. The parent limit does not bound items per order. For unbounded associations, offer a separate paginated child endpoint or a verified dialect-specific per-parent strategy. Traditional preload `Limit(n)` is not a general per-parent limit. Capture real SQL to verify query count; do not promise exactly two statements if hooks or nested preloads add more.

## Atomic state transition

Assume a positive primary key and tenant ID. This sets the state only when it is currently pending, without a separate read/update race:

```go
result := db.WithContext(ctx).Model(&Order{}).
    Where("id = ? AND tenant_id = ? AND status = ?",
        orderID, tenantID, "pending").
    Update("status", "cancelled")
if result.Error != nil {
    return result.Error
}
if result.RowsAffected != 1 {
    return ErrOrderNotCancellable
}
```

The error intentionally does not reveal whether another tenant owns the ID. If cancellation also changes another table, put those writes in one transaction and propagate the same `tx` to every helper. Do not pretend a database transaction makes a remote refund atomic.

## Inspect SQL without interpolating values

```go
var rows []Order
stmt := db.WithContext(ctx).Session(&gorm.Session{DryRun: true}).
    Where("tenant_id = ? AND status = ?", tenantID, status).
    Order("id ASC").Limit(20).Find(&rows).Statement
// Inspect stmt.SQL.String() and stmt.Vars separately.
// Do not concatenate them into executable SQL or log sensitive bind values.
```
