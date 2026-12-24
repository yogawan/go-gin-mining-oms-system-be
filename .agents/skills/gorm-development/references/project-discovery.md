# Discover the project before changing it

Use this for unfamiliar applications, API changes and generated-code tasks. Read only the affected path; do not inventory the entire repository for a small edit.

## Build a compact evidence map

| Question | Inspect | Consequence |
| --- | --- | --- |
| Which module actually builds this package? | Nearest go.mod, go.work, replace directives, vendor mode and build/test commands | Resolve the effective dependency, not a version in an unrelated module. |
| Which database behavior applies? | Driver import/version, sanitized DSN options, deployment/test configuration | Record database/version as unknown if only a driver is known; never infer production from a SQLite test. |
| Which API surface is used? | Adjacent data-access methods, gorm.G calls, generated headers and generation commands | Preserve the surface; compile against actual signatures. |
| Who configures behavior? | Open/config code, callbacks, hooks, scopes, logger and plugin registration | Retain naming, soft-delete, routing, translation and access policies. |
| Where should edits go? | Models, migration directory, generator source/config, tests and callers | Edit generator inputs and regenerate; do not patch generated output by hand. |
| Which invariants must survive? | Request DTOs, authenticated identity, constraints, transaction callers and response mapping | Preserve ownership, omission/null semantics, atomicity and error contracts. |
| How is a change validated? | Existing test harness, fixture setup, generation/migration commands | Reuse project tools; do not invent a new service or upgrade dependencies unnecessarily. |

Useful local searches include `gorm.Open`, `gorm.G[`, `Transaction(`, `AutoMigrate`, `dbresolver`, `go:generate`, `Code generated`, `WithContext`, `Scopes`, and `TranslateError`. They are search hints, not a fixed sequence. Avoid printing credentials or reading unrelated secret configuration.

## Select the next step

- Known API and schema: implement the requested change using neighboring conventions.
- Unknown version/signature: inspect resolved module source or official version-compatible documentation before coding.
- Existing code generation: find the maintained input, regenerate with the pinned tool, inspect diff and compile callers.
- Missing business choice: identify the precise decision needed, such as whether a deleted email can be reused. Continue work not dependent on it; do not silently choose irreversible semantics.
- Production behavior available only from configuration: report the evidence boundary; do not present a local test as production verification.

For a substantial task, summarize only facts that affect implementation: API/version, dialect, access scope, generation/migration ownership, selected files and validation method. Do not add a ceremonial discovery report to every small patch.

Sources: [GORM configuration](https://gorm.io/docs/gorm_config.html), [Typed API guidance](typed-apis.md).
