# Verification guide

Choose cases relevant to the change; this is not a mandatory exhaustive suite.

| Change | Useful behavioral evidence |
| --- | --- |
| Access filters / OR | Seed two tenants with overlapping statuses. Only the current tenant is returned, including every OR branch. Check count and child queries too. |
| User input | A quote-containing value is matched as data; unknown sort/column choices are rejected. Inspect bound SQL rather than relying on escaping in logs. |
| Zero-value filters/updates | Seed true/false and nonzero/zero values. Verify the intended false/zero predicate or write is present. |
| Pagination | Include ties on the non-unique sort field. Concatenated pages have the intended order and no omissions/duplicates on a fixed dataset. Check boundary and excessive sizes. |
| Empty results | Verify the intended empty list or not-found error. Do not treat Find's nil error as proof of existence. |
| Associations | Multiple parents, zero/multiple children, tenant-scoped children, and bounded fan-out. Capture actual statement count. |
| Conditional update | Wrong tenant and invalid state do not change a row. Exactly one transition succeeds for an already-transitioned row. Concurrent behavior requires the target database. |
| Transactions | Inject failure after the first write and verify rollback. Ensure helpers receive tx, not the outer db. |
| Query reuse | Run independent queries with different predicates and verify no accidental accumulation. |

## Performance evidence

Record the database/version, relevant schema/indexes, data distribution and scale, query count, returned rows, and representative latency. Compare equivalent semantics and workloads. A lower query count alone is not proof of lower latency.

Start with a non-executing EXPLAIN where supported. EXPLAIN ANALYZE executes the statement; use an authorized disposable database or a suitable read-only workload. Never run write statements on a real database merely to obtain a plan. Use the driver's parameter binding for plan inspection instead of interpolated SQL logs.

Inspect scans, estimated/actual rows when available, joins, sorts, limit placement and index usage. An index is not always better than a scan on small tables. Do not create/drop indexes, change isolation or alter production pool settings as a side effect of analysis.

## Beyond queries: feature-level verification

| Area | Evidence to add when affected |
| --- | --- |
| Setup | Open/ping error behavior; request cancellation; pool closed only by its owner. |
| Model/default/null | Insert an explicit false/zero, an omitted default and NULL where supported; verify round-trip values. |
| Migration | Start from the prior schema with data, apply the change, verify preservation and new constraints. Empty-database AutoMigrate alone is insufficient. |
| Create/upsert | Unique constraint actually rejects duplicates; upsert updates only intended fields and retains identity. |
| Patch | Omitted fields remain unchanged; explicit zero values persist; forbidden request fields are not written. |
| Delete/restore | Soft-deleted row disappears from scoped reads but still exists; restoration/hard-delete behaves deliberately. |
| Relations | Linking/clearing relations does not unexpectedly delete target rows; loading has correct cardinality. |
| Hooks/types | Hook failures propagate; custom/serialized fields round-trip NULL, empty and valid data and reject invalid input. |
| Generated code | Regenerate from inputs, compile users and inspect unexpected diffs; do not test only handwritten stand-ins. |
| Routing/locking | Actual source/replica or target-dialect test, including expected staleness/conflict behavior. |

Use disposable fixtures. SQLite in-memory databases are connection-sensitive: a plain `:memory:` database is per connection; use a deliberately managed shared configuration or a temporary file when the pool opens multiple connections. Migration DDL, foreign-key enforcement and lock semantics must be tested for the target database/version. Mocked SQL expectations do not establish these behaviors.
