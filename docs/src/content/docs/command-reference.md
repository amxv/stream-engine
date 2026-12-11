---
title: CLI and HTTP API
description: Command syntax, JSON examples, HTTP routes and authentication.
order: 3
category: Reference
---
## CLI

The CLI reads JSON from standard input and writes JSON to standard output for processing commands.

| Command | Purpose |
| --- | --- |
| `schema config` / `schema candidate` | Print the JSON schema |
| `config show --effective` | Show configuration |
| `config validate --config FILE` | Validate configuration |
| `parse` | Normalize one candidate object |
| `rank` | Rank a candidate array and format streams |
| `explain` | Show ranking decisions, exclusions and evidence |
| `serve` | Start the HTTP API and addon |
| `--version` | Print version |
| `upgrade --check` | Check for a newer release |
| `auto-update on\|off\|status` | Manage opt-in updates |

Pass `--config FILE` to processing commands to override defaults. Exit 2 indicates invalid input; exit 1 indicates runtime failure.

### Example

Save this synthetic array as `streams.json`:

```json
[
  {"id":"a","filename":"Example.2024.IMAX.2160p.WEB-DL.DV.HDR10","seeders":40,"availability":"p2p"},
  {"id":"b","filename":"Example.2024.1080p.WEB-DL","seeders":1700,"availability":"p2p"}
]
```

```sh
stream-engine rank < streams.json
stream-engine explain < streams.json
```

Explanations omit playback descriptors and identities. Rank results include them, so keep sensitive inputs and outputs private.

## HTTP routes

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/healthz` | Health check |
| GET | `/v1/schema` | Configuration and candidate schemas |
| POST | `/v1/parse` | Normalize one candidate |
| POST | `/v1/rank` | Rank a candidate array |
| POST | `/v1/explain` | Explain ranking |
| POST | `/v1/torbox/cache` | Optional TorBox cache check |

Private mode requires `Authorization: Bearer <api-token>` for the /v1 routes. The health check does not require a token.

```sh
curl -X POST https://your-addon.example/v1/explain \
  -H "Authorization: Bearer $STREAM_API_TOKEN" \
  -H 'Content-Type: application/json' \
  --data-binary @streams.json
```

## Stremio routes

Stremio uses a separate feed token in these URLs:

- `/stremio/<feed-token>/manifest.json`
- `/stremio/<feed-token>/stream/movie/<imdb-id>.json`
- `/stremio/<feed-token>/stream/series/<imdb-id>:<season>:<episode>.json`

See [self-hosting](/docs/deployment) for setup. On an unconfigured loopback server, token-free routes are available for testing.
