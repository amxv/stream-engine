---
title: Self-host the Stremio addon
description: Configure and run your own Stream Engine service locally or on Vercel.
order: 2
category: Setup
---
Stream Engine is a stateless addon that ranks streams from your configured providers. It does not index media or supply a public stream feed. No database or background worker is required.

## 1. Configure your service

Use private environment variables:

| Variable | Required | Purpose |
| --- | --- | --- |
| `STREAM_UPSTREAMS` | For streams | Comma-separated authorized addon base URLs |
| `STREAM_FEED_TOKEN` | Production | URL-safe secret, at least 32 characters |
| `STREAM_API_TOKEN` | Production / TorBox | Separate secret, at least 32 characters |
| `STREAM_CONFIG_JSON` | No | Override filters and ranking defaults |
| `TORBOX_API_KEY` | TorBox only | Your TorBox account key |
| `STREAM_PUBLIC_BASE_URL` | TorBox only | Your addon origin, without a path |

Use HTTPS upstreams in production. The server accepts up to eight providers, with optional manifest suffixes but no URL query strings or embedded user/password credentials. Only use upstreams that provide title-matched metadata you are authorized to access.

Generate two distinct random tokens (for example, run `openssl rand -hex 32` twice). Keep both private. The feed token belongs in the Stremio installation URL; the API token is used for management requests.

See [configuration](/docs/configuration) and [TorBox](/docs/torbox) for optional settings.

## 2. Choose a host

### Local server

Build the binary using the [quickstart](/docs/quickstart). Set the environment variables in your shell or service manager, then run:

```sh
./dist/stream-engine serve --listen 127.0.0.1:8787
```

The default loopback listener is for local testing. A non-loopback listener requires both tokens; use an HTTPS reverse proxy for remote clients. The binary does not automatically load dotenv files.

### Vercel

1. Import your fork into Vercel as a new project. Use the repository root and the **Other** framework preset.
2. Set the environment variables above in the project's environment settings.
3. Deploy the project. Git-triggered deployments are disabled by the included configuration; use a manual production deployment (for example, `vercel --prod` from the linked repository root).
4. Ensure Stremio can access the addon without an interactive Vercel login. Stream Engine's own tokens protect its endpoints.

## 3. Check the service

Open `https://your-addon.example/healthz`. A working service returns `{"ok":true}`.

The health endpoint verifies server configuration, not provider availability. Test a stream request using your authorized media before relying on the addon.

## 4. Install in Stremio

Use your deployed addon origin and your own feed token in the manifest URL:

```text
https://your-addon.example/stremio/<feed-token>/manifest.json
```

Install this URL through Stremio's addon interface. Do not post the full URL publicly: it grants access to your feed.

The addon supplies movie and series streams. It does not supply a catalog. Its ordering applies within its own stream list, not across other installed addons.

## Troubleshooting

| Symptom | Check |
| --- | --- |
| 401 Unauthorized | Correct feed token in the URL or Bearer API token |
| 400 Invalid ID | Movie IDs use IMDb IDs; series include season and episode |
| 503 Invalid server config | Distinct tokens, valid upstream URLs and required TorBox origin |
| 503 No providers | Set `STREAM_UPSTREAMS` |
| 502 Upstream failure | Check provider connectivity and configuration |
| Empty stream list | Check filters, upstream matches and optional TorBox cache availability |

Keep token-bearing URLs and API keys out of logs and bug reports.
