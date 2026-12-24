# Troubleshoot from observable evidence

Begin with the symptom, expected behavior, actual behavior and a small reproduction. Identify the last successful boundary before changing code or tuning settings. Keep production observation within the user's authorization; use redacted values and disposable fixtures for experiments.

| Symptom | First evidence | Distinguish | Useful next step |
| --- | --- | --- | --- |
| Missing/unexpected rows | Predicate SQL plus bind types, scopes, soft-delete and destination PK | Zero-value omission, OR grouping, stale query state, wrong tenant, wrong database | Reproduce with a tiny fixture and inspect the exact predicate |
| Parent count/page wrong | Join shape, distinct/group/limit placement, parent/child cardinality | Row multiplication versus paging/count logic | Compare parent IDs before and after relation loading |
| Write appears successful but value unchanged | Error, affected rows, selected fields, input presence, hooks | Omitted zero, no matching row, no-op, read from replica | Read the authorized row from the source and compare actual values |
| Read stale after write | Commit outcome, resolver registration, selected source/replica, timestamps | Replica lag versus uncommitted/failed update or application cache | Verify source read and route the consistency-critical path deliberately |
| Endpoint slow but database query fast | Request trace, pool wait deltas, connection usage, rows/conversion time | Pool contention, query count, network/result transfer versus SQL execution | Measure the dominant component before index/pool changes |
| Database statement slow | Plan, row counts/distribution, indexes, lock waits | Scan/sort/join work versus blocking | Test one justified change on representative data |
| Scan/serialization failure | Driver type, destination field, NULL/malformed data, serializer | Schema mismatch versus data conversion | Round-trip representative values without logging secrets |
| Deadlock/serialization errors | Driver code, transaction boundaries, operation/lock order | Transient conflict versus invariant/design defect | Review lock ordering/isolation and replay safety before retry |
| Code does not compile after regeneration | Effective dependencies, generator command, inputs and diff | Tool/runtime mismatch versus manually edited outputs | Reproduce generation with pinned tools; avoid an unrelated upgrade |

## Evidence discipline

Inspect placeholder SQL and parameters separately. DryRun reveals query construction, not actual execution plans, preload counts or deployed schema. Logger/ToSQL interpolation is not an executable parameter-safe statement.

For pool waits, compare counter deltas over a known interval, not cumulative totals alone. For replicas, collect route evidence rather than inferring lag from a single stale response. For performance, record workload and before/after measurements without claiming causality from one noisy run.

Conclude with the observed cause, the evidence supporting it, the smallest correction and the regression check. If access prevents narrowing the cause, distinguish confirmed facts from hypotheses and specify the next observation needed; do not replace uncertainty with tuning guesses.

Sources: [Logger](https://gorm.io/docs/logger.html), [SQL builder](https://gorm.io/docs/sql_builder.html), [DBResolver](https://gorm.io/docs/dbresolver.html), [sql.DB](https://gorm.io/docs/generic_interface.html), [Errors](https://gorm.io/docs/error_handling.html).
