---
name: wang-elasticsearch
description: "Build and send bounded Elasticsearch HTTP request descriptors."
---

# wang-elasticsearch

Use the exact package API, not a guessed standard-library equivalent.

- Package: `wang-elasticsearch`, manifest version `0.1.0`, entry `src/Lib.wang`.
- Source revision: `9ddbe76f5fd493358c4cc505da98c8802df3dccf` (reviewed source, not a release tag).
- Catalog source evidence: `546255b6596acf6fc4befed074c7df117cec054d` (historical proof may differ from the source revision).
- Declared dependency aliases: none. Preserve a checked lock and the configured shared cache.
- Read `wang.toml`, `src/Lib.wang`, and `README.md` before implementing a consumer; exact signatures and limitations live there. Relative imports are case-sensitive.
- For a new consumer, the named-ref descriptor is `Elasticsearch = { git = "https://github.com/neko233-com/wang-elasticsearch", branch = "main" }` under `[dependencies]`. Verify the resolved commit against the source you reviewed and retain its exact lock. Import with `import Elasticsearch;`. Do not silently update an existing lock.

## Choose the API

`NewClient`, `BuildGet`, `BuildIndex`, `BuildSearch`, `Search`, `GetOnSocket`

- Use trusted endpoint and explicit index/document/query arguments; distinguish transport result and HTTP/server error before interpreting JSON.

## Boundaries

- Root legacy explicit plaintext local/testing only. No default TLS downgrade or real cluster. Optional HTTPS separate package.

## Local validation

- Start with `wang check .`; run only the affected existing test group(s): `tests/Elastic.test.wang`.
- Example from repo root: `wang test tests/Elastic.test.wang --strict -j 1` and `wang test tests/Elastic.test.wang --strict --native -j 1`. These are commands, not new verification receipts. Use only the changed test group during development; use explicit synthetic/local service fixtures and remove only owned scratch processes/files.
- If the checked compiler or dependency rejects older syntax, migrate intentionally with tests; never disable ownership to hide a diagnostic. Do not claim TLS, live service, platform or production acceptance beyond actual evidence.

- Pure shared `PlanGet`, `PlanIndex`, `PlanSearch`, `CheckedJsonObject` reuse exact paths and bounded object validation. Strict VM/native targeted1/1 and prior6/6 each. Read optional HTTPS child skill for fixed index, independent trusted endpoint and no automatic replay.

- Optional official stock0 HTTPS actual22/22 on exact cold four-row graph, fixed-index request/credential policy and unknown/no replay. Native Linux amd64 target guest on AArch64 Kiri, no real cluster or WBC TLS. See child immutable receipt.

- Exact canonical current source 9ddbe76f5fd493358c4cc505da98c8802df3dccf, HTTP efa2511; CWANG=0 strict retirement19f primary root 7/7 local VM actual and HTTPS local graph 10/340/52 ownership clean. Historical native/cloud/service proofs stay version-scoped.
