# Associations

For choosing Preload, JOIN or EXISTS, use the [decision guide](decisions.md).

## Define the relationship first

| Relationship | Key ownership to inspect |
| --- | --- |
| Belongs to | Current record holds the foreign key pointing to the referenced record. |
| Has one / has many | Related record holds the foreign key pointing back to this record. |
| Many to many | Join table holds both references; inspect its composite uniqueness/keys. |

Use `foreignKey`/`references` when departing from conventions; verify which side holds each key. An alternate referenced key may need a unique constraint. Custom join tables require deliberate keys, hooks and deletion behavior. For polymorphic relationships, verify discriminator values and note that ordinary foreign keys may not enforce all ownership semantics.

Before connecting supplied IDs, verify that the referenced rows are accessible and belong to the correct tenant. A foreign key proves existence, not authorization or same-tenant ownership.

## Read relationships

Use `Preload` for intentional eager loading; it issues additional queries. Nested preloads increase work. Keep key columns needed to map associations when narrowing projections. Count real statements and inspect fan-out.

Join preload is for supported one-to-one relationships. Joining a collection can duplicate parents, alter LIMIT semantics and inflate counts. Filter parents with EXISTS/subqueries where appropriate, then load the bounded collection separately. A filter inside Preload filters children, not necessarily the parent list.

Do not assume Traditional `Preload(... Limit(n))` limits each parent's children. Verify version-specific per-record facilities in Generics or use a dialect-aware strategy. Parent pagination alone does not bound child volume.

## Write relationships

Creation/update may automatically persist association references. Decide whether this operation creates related entities, links existing entities, or fully updates a graph; use `Select`/`Omit` and `FullSaveAssociations` intentionally.

For many-to-many creation, omitting `Languages.*` and omitting `Languages` have different meanings: skipping related upserts versus skipping relation processing. Check generated SQL for the chosen behavior, rather than treating all omit paths as interchangeable.

Association Mode expects a source model with an appropriate primary key. Handle its error. `Append`, `Replace`, `Delete` and `Clear` mostly manage references/join rows; do not assume they delete target records. Conversely, database ON DELETE actions and explicit deletion with selected associations can remove data. Choose one coherent lifecycle policy and test it.

Use an explicit transaction if parent, relation and additional application writes must be atomic. Pass the same tx to helpers and authorize every supplied related ID.

Sources: [Associations](https://gorm.io/docs/associations.html), [Preload](https://gorm.io/docs/preload.html), [Belongs to](https://gorm.io/docs/belongs_to.html), [Has many](https://gorm.io/docs/has_many.html), [Many to many](https://gorm.io/docs/many_to_many.html).
