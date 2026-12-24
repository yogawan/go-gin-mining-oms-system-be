# Generics, Gen and GORM CLI

These are related but distinct ways to use GORM. Do not infer one API's signatures from another.

## Generics API

Available from GORM v1.30.0. It adds typed operation results without requiring generation:

```go
u := User{Name: "Ada"}
err := gorm.G[User](db).Create(ctx, &u)
// Handle err before using u.ID.
found, err := gorm.G[User](db).Where("id = ?", u.ID).First(ctx)
// Handle err before using found.
```

Traditional and Generics share the underlying GORM database and can coexist. Generic finishers take context; do not append `.Error` to their returned Go values. `Save` and `FirstOrCreate` are intentionally absent. Verify `Updates`, joins and preload builder signatures against installed source; do not assume all operations have identical return shapes.

For a transaction, construct `gorm.G[User](tx)` inside the transaction and pass the caller context. Types do not remove SQL-fragment injection risk or enforce authorization.

## gorm/gen

Locate the generator program, its pinned version, configuration, source models/database schema and generated directory. Reuse generated typed fields and query objects where the project already uses them. Do not write hand-guessed generated method names.

Edit model/config/interface inputs, run the documented generator, inspect the output diff and compile callers. Preserve custom type mappings, serializers, nullable fields, field tags and naming conventions. Regenerating from a database requires an authorized schema source and may not preserve handwritten model customizations unless configured.

Generated files are outputs: avoid manual patches that will disappear next run. Separate generator-version upgrades from ordinary feature changes unless required and authorized.

## GORM CLI

The CLI generates typed methods from SQL-comment interfaces and model helpers. Inspect the installed version, configuration and current CLI docs; this is not interchangeable with gorm/gen's generator program.

Preserve the application's generation entrypoint and chosen typed/untyped mode. Review raw SQL templates for bound values, trusted identifiers, null/result mapping and dialect semantics. Regenerate reproducibly and verify a second generation produces no unexpected diff.

Compilation checks method/type compatibility, not whether a query implements the user's intent, whether access is restricted, or whether the deployed schema matches. Test those separately.

## Choosing for a new project

Use the user's preference and team conventions. Generics can provide typed results without a generation step; Traditional remains suitable for established code; generators offer stronger typed field/query surfaces with an additional build workflow. Explain the relevant tradeoff without requiring a switch or an upgrade for unrelated work.

Sources: [Generics](https://gorm.io/docs/the_generics_way.html), [Gen](https://gorm.io/gen/), [GORM CLI](https://gorm.io/cli/).
