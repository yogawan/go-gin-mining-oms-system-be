# Translate business rules into data contracts

Before choosing structs or ORM calls, identify which failures must be impossible and who enforces that rule. The model expresses representation; the database, application and authorization layer each enforce different parts.

| Requirement | Application responsibility | Persistent/concurrent enforcement |
| --- | --- | --- |
| User claims a reward at most once | Validate authenticated user and reward eligibility; define repeat-call response | Unique key over the intended claim identity, plus atomic writes for related balances |
| Email unique within a tenant | Normalize according to the explicit product rule; map conflict to a useful result | Composite unique key; account for database collation and soft-delete/reuse policy |
| Account cannot go below zero | Validate operation and amount | Conditional arithmetic update/check constraint or appropriate transaction design |
| Order references a tenant's customer | Verify access and ownership | FK proves existence; same-tenant relation may require composite constraints and/or enforced application checks |
| PATCH may clear a nickname | Preserve field presence separately from field value | Store NULL deliberately; omission must leave existing data unchanged |
| Cancellation must eventually emit an event | Define idempotency and delivery semantics | Persist state change and outbox entry together; deliver/retry outside the database transaction |

Do not add all mechanisms to every feature. Choose enforcement that matches the actual invariant and database support.

## Resolve representation before defaults

For each ambiguous field, distinguish:

- Input omitted: no requested change for PATCH, or apply the creation policy.
- Explicit NULL: clear a nullable field only if the API permits it.
- False/zero/empty: a real value, not necessarily omission.
- Generated/default value: define whether the application or database owns it.

A pointer field alone may collapse omitted and explicit JSON null during decoding. Use a presence-aware DTO when all states matter; the persistence model need not share the request DTO's type.

For money, identify currency, scale and overflow behavior. For timestamps, identify timezone, precision and ordering. For identifiers, identify uniqueness scope and allocation ownership. These are decisions to extract from requirements, not defaults to invent.

## Example: claiming a reward

A pre-read can improve a user message but cannot enforce uniqueness under concurrent requests. Define the claim key, enforce it in the database, and make related writes atomic. Classify a duplicate as a repeat or conflict according to the request's semantics. Return an existing result only after verifying ownership and, for an idempotency key, matching the request payload. Different payloads must not silently share a key.

Verify persisted constraints and concurrent behavior on the target database. A single-threaded success test does not establish race safety. See [transactions](transactions.md) and [errors/recovery](errors-recovery.md).

Sources: [Models](https://gorm.io/docs/models.html), [Constraints](https://gorm.io/docs/constraints.html), [Indexes](https://gorm.io/docs/indexes.html).
