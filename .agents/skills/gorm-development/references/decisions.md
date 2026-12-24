# Choose an implementation by semantics

Use this when multiple APIs could plausibly satisfy a task. State the deciding requirement and tradeoff; avoid treating one API as universally best.

| Decision | Prefer when | Check before choosing |
| --- | --- | --- |
| Preload | Need a parent graph with collections without multiplying parent rows | Child fan-out, extra queries, association keys and scope; it does not filter parents automatically |
| JOIN | Need relational filtering/projection or supported one-to-one loading | Collection joins can duplicate parents and change pagination/count semantics |
| EXISTS/subquery | Filter parents by child existence without returning the child graph | Correct correlation, tenant scope and target-database plan |
| Conditional UPDATE | One row's expected state/version determines whether a transition can happen | Changed-row semantics, access predicate, clear zero-row outcome |
| Row lock | A supported database must serialize a multi-step read/check/write over existing rows | Transaction duration, lock order, isolation and missing-row/predicate protection |
| Optimistic version | Conflicts are tolerable and should be detected without holding a long lock | Every writer participates; define conflict response and replay semantics |
| ORM builder | Query is clear with the current API and model behavior is desired | Avoid hiding complex SQL behind an unreadable chain |
| Raw SQL | CTEs, windows or dialect features are clearer/necessary | Bind values; explicitly restore authorization and soft-delete rules; verify result types |
| Offset pagination | Bounded small datasets or random page jumps are required | Stable ordering, deep-page cost, changes between requests |
| Keyset pagination | Sequential/deep traversal with a defined stable sort | Composite cursor including unique tie-breaker, null/precision handling; no automatic snapshot guarantee |
| Plain/nullable fields | Standard scalar representation is enough | Omitted versus NULL versus zero semantics |
| Serializer | Store a structured Go value as one serialized field | Query/index requirements and round-trip behavior; serialization is not encryption |
| Custom Scanner/Valuer | The database representation needs deliberate conversion | Driver inputs, malformed/NULL behavior and migration type mapping |

## Keep the decision small

1. Restate the required result and invariants in concrete terms.
2. Check the existing implementation and database capabilities.
3. Choose the simplest compatible option and name its meaningful cost.
4. Verify the failure mode most likely to invalidate that choice.

Example: a request for 20 orders with line items does not imply joining and limiting a multiplied row set. Page the authorized parent set, then load its items deliberately. If items are unbounded, choose a child paging contract. Confirm parent count and child-query volume in a fixture.

Adding a generic repository interface, custom DSL, cache or plugin is not a prerequisite for using GORM well. Introduce abstraction only for a demonstrated application need.

Sources: [Preload](https://gorm.io/docs/preload.html), [Advanced queries](https://gorm.io/docs/advanced_query.html), [SQL builder](https://gorm.io/docs/sql_builder.html), [Custom types](https://gorm.io/docs/data_types.html).
