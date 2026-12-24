# Change a populated database across deployments

Use the existing migration system. Producing migration files does not imply applying them. Adapt SQL to the target database/version; this guide is a workflow, not universal online-DDL syntax.

## Establish the starting state

Inspect current schema, prior migration head, row volume, relevant duplicates/NULLs, constraints and consumers. Distinguish verified data from estimates. Identify old/new application versions that may coexist, including jobs and consumers outside the main service. Do not run exploratory writes on production.

## Plan intermediate states

| Phase | Deliverable | Gate before proceeding |
| --- | --- | --- |
| Expand | Add compatible storage/index structures; retain old fields | Existing application still reads/writes successfully; DDL lock/rewrite implications reviewed |
| Bridge | New code tolerates old rows and writes necessary representations | All concurrent writers, including old versions, preserve the transition contract |
| Backfill | Bounded, restartable batches with progress/checkpoint and throttling | Values derive from a valid source; retries do not overwrite newer values; inconsistent rows identified |
| Verify | Counts plus semantic validation and relevant constraint checks | No invalid remaining rows; new writes cannot reintroduce violations |
| Enforce/cut over | Tighten constraints and move readers/writers in a safe order | Old writers drained or proven compatible; target dialect DDL behavior tested |
| Contract | Remove deprecated code/storage | No consumers remain, rollback window closed, data recovery expectations explicit |

Not every change needs all phases. A small additive field may be straightforward; document why the shorter path is compatible.

## Example: a required delivery zone

An existing orders table gains `delivery_zone NOT NULL`, but old application instances do not supply it. Do not choose an arbitrary default simply to satisfy the migration. Establish an authoritative mapping, allow a compatible intermediate representation, backfill while handling concurrent writes, then enforce non-null only once every writer is compatible. If some old addresses cannot be mapped, leave them as unresolved evidence and define a business resolution path.

During backfill, update only eligible rows with explicit predicates. Record batch boundaries, progress and failure recovery. Long-running snapshots, DDL transactions and lock avoidance differ by engine/version; verify rather than promise zero downtime.

## Recovery and validation

Define application rollback separately from schema/data rollback. Keeping an added nullable column can permit an application rollback; removing a column or transforming data lossily may require restore/forward repair. A down migration is not automatically data recovery.

Test from the previous schema with representative data, replay the migration/backfill, check intermediate old/new read/write compatibility, and exercise restart after partial progress. Check generated-model/caller changes as well as DDL. Report exactly which dialect and phase were tested.

Sources: [GORM migration](https://gorm.io/docs/migration.html). For DDL syntax and lock behavior, consult the installed database's versioned documentation.
