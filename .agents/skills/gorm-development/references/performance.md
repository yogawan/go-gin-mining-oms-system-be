# Performance and operations

For symptom-driven diagnosis before tuning, read [troubleshooting](troubleshooting.md).

## Diagnose before tuning

Separate query cost, result volume, network latency, pool waiting, lock waiting and application conversion/allocation cost. Collect a representative slow path with parameter values redacted. Record database/version, indexes, data scale/distribution and equivalent workload before comparing changes.

- Count executed statements to find N+1, hooks or unexpected association writes.
- Inspect selected columns, returned row/byte volume, batch sizes and pagination.
- Inspect the actual plan and cardinality estimates before adding indexes or hints. An index/extra join is not automatically faster.
- Inspect pool `Stats()` such as in-use/idle counts and wait count/duration. Increasing max connections can overload the database rather than improve throughput.
- Inspect lock waits and transaction length when latency appears only under concurrency.

Use the query patterns and [testing guide](testing.md) for bounded pagination, preload fan-out and safe plan inspection. Run database-specific performance tests on the target dialect, not SQLite as a proxy.

## Tuning choices and their costs

| Choice | What to verify |
| --- | --- |
| Projection / narrower response model | Required association keys retained; sensitive/large fields omitted. |
| Batching / streaming | Parameter and memory limits, order, error recovery, transaction size; close rows and check iteration errors. |
| Prepared statements | Repeated query shapes, statement-cache cost, driver/proxy compatibility and connection lifetime. |
| Default transaction bypass | Whether the operation is actually one atomic statement; association writes/hooks may add statements. Never disable solely from a generic benchmark. |
| Composite/covering indexes | Actual predicates and order, plan improvement, write/storage cost and deployment locks. |
| Caching | Invalidation, user/tenant scope, stale-read tolerance and memory limits. Do not add it to hide an unexplained query regression. |
| Pool/lifetime settings | Total connections across service instances, server/proxy limits, churn and pool-wait observations. |

## Sources, replicas and routing

If DBResolver is installed, verify table/model routing, operation classification and Raw SQL behavior. Replica reads may lag. For read-after-write or locking reads requiring the source, explicitly choose write/source routing using the installed plugin API. Choose routing before starting the transaction; do not assume a transaction changes connections midway.

Sharding is an application constraint, not just a speed switch: identify shard keys, cross-shard query limits, key generation and transaction boundaries. Preserve plugin-specific rules and test supported operations; do not install a sharding plugin as an incidental optimization.

## Logging and observability

Use the project's logger/tracing interfaces and caller context. Keep DSNs, credentials and sensitive bind values out of logs. Configure slow-query thresholds based on service requirements. Debug logging and interpolated SQL are diagnostic output, not executable parameter-safe statements.

Instrument operation latency, query count, errors and pool pressure without high-cardinality metric labels such as raw SQL with user IDs. Tracing may add latency/volume; scope it appropriately.

Sources: [Performance](https://gorm.io/docs/performance.html), [sql.DB](https://gorm.io/docs/generic_interface.html), [Logger](https://gorm.io/docs/logger.html), [DBResolver](https://gorm.io/docs/dbresolver.html), [Sharding](https://gorm.io/docs/sharding.html).
