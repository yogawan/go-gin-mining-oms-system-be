---
name: gorm-development
description: Implement, maintain, and troubleshoot Go applications using GORM, including models, migrations, CRUD, associations, transactions, performance, and typed APIs. Use when application code or database behavior depends on GORM; follow installed versions and existing project conventions.
---

# GORM Application Development

Help an agent implement a complete GORM-backed feature, not merely produce a query snippet. Use real APIs from the project's installed versions. Preserve business semantics, access boundaries and existing conventions. Provide code and verification appropriate to the requested change, without expanding it into unrelated infrastructure work.

## Orient before implementation

Inspect `go.mod`, the driver and database version, connection setup, relevant models, migration mechanism, scopes, hooks, plugin registration, generated-code configuration and nearby tests. Determine:

- Is this new application code, an existing feature, a bug, a performance investigation, or a schema rollout?
- Does the project use Traditional GORM, `gorm.G[T]`, Gen, or GORM CLI output? These are different API surfaces. Follow the local style and version; do not upgrade or switch generators as a side effect.
- What data and invariants are involved: null versus zero, ownership/tenant boundaries, uniqueness, relation cardinality, deletion policy and concurrent state changes?
- Which environment may be used for validation? This skill does not itself grant production database access or permission to apply migrations.

For unfamiliar repositories or dependency/API changes, follow [project discovery](references/project-discovery.md). This skill focuses on applications using GORM; changes to GORM or driver internals require the target repository's contributor workflow.

Infer answers from code. Ask only when a missing choice changes correctness or the requested scope. State unverified schema, workload and deployment assumptions.

## Route by task

Read only the relevant references, following links for a feature that spans topics. Do not load every document for a simple CRUD edit.

| Task | Reference |
| --- | --- |
| Understand an existing repository and its modification boundaries | [Project discovery](references/project-discovery.md) |
| Turn business rules into enforceable data invariants | [Data contracts](references/data-contracts.md) |
| Choose between multiple APIs or implementation strategies | [Decision guide](references/decisions.md) |
| Evolve a populated database across deployments | [Migration and rollout](references/migration-rollout.md) |
| Diagnose incorrect results, slow paths or stale reads | [Troubleshooting](references/troubleshooting.md) |
| Map errors, retry safely, handle uncertain outcomes | [Errors and recovery](references/errors-recovery.md) |
| Connect a database, choose API style, context/errors, pool lifecycle | [Setup and API selection](references/setup.md) |
| Model fields, keys, null/default semantics, constraints, indexes, schema evolution | [Models and migrations](references/models-migrations.md) |
| Create/batch insert, update/patch, upsert, delete/restore | [CRUD and write semantics](references/crud.md) |
| Filters, Raw SQL, SQL injection, scopes, pagination, count, aggregation | [Queries and security](references/queries.md), then [query patterns](references/query-patterns.md) when coding |
| Belongs-to, has-one/many, many-to-many, eager loading, relation writes | [Associations](references/associations.md) |
| Atomic changes, rollback, locks, optimistic concurrency, retries | [Transactions and concurrency](references/transactions.md) |
| Lifecycle hooks, serializers, custom types, callbacks and plugins | [Hooks and extensions](references/extensions.md) |
| Slow operations, indexes, query count, pool contention, replicas, logging | [Performance and operations](references/performance.md) |
| Generics, gorm/gen, GORM CLI, generated code maintenance | [Typed APIs and generation](references/typed-apis.md) |
| Regression tests, migration validation, dialect-specific behavior | [Behavioral verification](references/testing.md) |

## Implement the whole affected path

Before coding, select the smallest path that satisfies the task:

- New feature: define data invariants, choose operations, implement the affected layers, verify failures as well as success.
- Existing behavior change: locate the current path, preserve its unmodified contracts, add a focused regression.
- Incident or slow query: gather evidence and narrow the cause before proposing a change.
- Schema rollout: design intermediate states and compatibility gates before executing DDL.

For a new feature, connect the relevant model, schema change, data operation, error behavior and tests. For a narrow fix, change only affected layers; do not create a repository abstraction, migration or plugin just to satisfy a checklist.

Keep these invariants across topics:

1. Bind data values; allowlist identifiers and SQL fragments. Parameterization does not provide authorization.
2. Preserve trusted user/tenant scope in reads, relation operations and writes; do not accept identity from an untrusted payload as proof of access.
3. Carry caller context and use the transaction's handle throughout a transaction. Keep reusable root handles separate from initialized query state.
4. Choose APIs by semantics: struct zero-value omission, `Save` upsert behavior, soft deletion, automatic association writes and hook skipping are consequential, not cosmetic.
5. Enforce invariants with database constraints or concurrency control when needed; a Go pre-check alone does not prevent races.
6. Bound work and measure optimization claims. Do not disable transactions, enlarge pools or enable caches as universal defaults.
7. Treat migration generation, migration execution and production deployment as separate actions. Match the user's authorization and project workflow.

## Verify and deliver

Compile with the project's dependency versions. Run focused behavioral tests and the relevant existing checks. For dialect-specific migrations, locks, isolation, upserts or plans, use that database or explicitly report the untested boundary. DryRun and SQLite are useful but cannot establish all database semantics.

Report the concrete behavior, material tradeoffs, verification and remaining assumptions. Do not present type checking as proof of authorization, transaction safety or performance.

## Reference baseline

Official GORM documentation checked 2026-10-23; links are colocated with each topic. These are maintained decision guides, not an exhaustive copy of the manual. When a signature or dialect feature is uncertain, inspect installed source or current official documentation before writing it. Reusable instructions must not depend on private paths, credentials, a particular agent vendor or an external service.
