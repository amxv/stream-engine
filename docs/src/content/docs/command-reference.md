---
title: Command and API reference
description: JSON stdin/stdout, validation, and HTTP contracts for agents.
order: 2
category: Reference
---
| Command | Input | Output |
| --- | --- | --- |
| `schema config\|candidate` | none | JSON Schema |
| `config show --effective` | none | effective configuration |
| `config validate` | optional config file | validation result |
| `parse` | one candidate | normalized stream |
| `rank` | candidate array | ranked candidates and formatted streams |
| `explain` | candidate array | ranking keys, exclusions, evidence, warnings |
| `serve` | environment and flags | HTTP listener |

Use `--config FILE` to override local defaults and `--json` for explicit JSON mode. Exit 2 means invalid input, 1 means runtime failure. Never include secrets in candidate IDs. Explanations omit playback and identity; rank results contain them.

## HTTP

GET `/healthz`, GET `/v1/schema`, POST `/v1/parse`, POST `/v1/rank`, POST `/v1/explain`. Private mode uses Authorization Bearer authentication for /v1. Stremio GET routes use a separate feed token. See [deployment](/docs/deployment). With TorBox enabled, POST /v1/torbox/cache provides authenticated read-only cache diagnostics; see [TorBox](/docs/torbox).

### Input example

```json
[
  {"id":"a","filename":"Example.2024.IMAX.2160p.WEB-DL.DV.HDR10","seeders":40,"availability":"p2p"},
  {"id":"b","filename":"Example.2024.1080p.WEB-DL","seeders":1700,"availability":"p2p"}
]
```

## Native distribution

Template direct distribution supports verified release downloads, `upgrade --check`, and opt-in `auto-update`. No release is published yet.
