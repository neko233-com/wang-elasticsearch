---
name: wang-elasticsearch
description: "Build and send bounded Elasticsearch HTTP request descriptors."
---

<!-- wang-library-agent-skill:v1 -->
# wang-elasticsearch

Use the exact package API, not a guessed standard-library equivalent.

- Package: `wang-elasticsearch`, manifest version `0.1.0`, entry `src/Lib.wang`.
- Source revision: `b57aed15c6c6616b69e44dc5a1084aca0ee33801` (reviewed source, not a release tag).
- Catalog source evidence: `b57aed15c6c6616b69e44dc5a1084aca0ee33801` (historical proof may differ from the source revision).
- Declared dependency aliases: none. Preserve a checked lock and the configured shared cache.
- Read `wang.toml`, `src/Lib.wang`, and `README.md` before implementing a consumer; exact signatures and limitations live there. Relative imports are case-sensitive.
- For a new consumer, the named-ref descriptor is `elasticsearch = { git = "https://github.com/neko233-com/wang-elasticsearch", branch = "main" }` under `[dependencies]`. Verify the resolved commit against the source you reviewed and retain its exact lock. Import with `import elasticsearch;`. Do not silently update an existing lock.

## Choose the API

`NewClient`, `BuildGet`, `BuildIndex`, `BuildSearch`, `Search`, `GetOnSocket`

- Use trusted endpoint and explicit index/document/query arguments; distinguish transport result and HTTP/server error before interpreting JSON.

## Boundaries

- Plain HTTP local peer proof only, no authenticated real cluster/TLS or distributed performance acceptance.

## Local validation

- Start with `wang check .`; run only the affected existing test group(s): `tests/Elastic.test.wang`.
- Example from repo root: `wang test tests/Elastic.test.wang --strict -j 1` and `wang test tests/Elastic.test.wang --strict --native -j 1`. These are commands, not new verification receipts. Use only the changed test group during development; use explicit synthetic/local service fixtures and remove only owned scratch processes/files.
- If the checked compiler or dependency rejects older syntax, migrate intentionally with tests; never disable ownership to hide a diagnostic. Do not claim TLS, live service, platform or production acceptance beyond actual evidence.
