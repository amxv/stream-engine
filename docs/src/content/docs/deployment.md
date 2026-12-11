---
title: Vercel deployment
description: Prepare the private stateless Go Function and independent docs site.
order: 4
category: Development
---
## API project

Create a Vercel project with repository root as Root Directory and Framework Other only when ready to deploy. `api/stream.go` exports a single HTTP handler. `vercel.json` rewrites public paths to this function. No database or background worker is required.

Set environment variables privately:

| Variable | Purpose |
| --- | --- |
| STREAM_FEED_TOKEN | Random secret of at least 32 characters for Stremio |
| STREAM_API_TOKEN | Separate random secret of at least 32 characters for JSON API |
| STREAM_UPSTREAMS | Comma-separated authorized HTTPS provider base URLs |
| STREAM_CONFIG_JSON | Optional JSON config override |
| TORBOX_API_KEY | Optional private TorBox key |
| STREAM_PUBLIC_BASE_URL | Actual HTTPS addon origin, required in TorBox mode |

Use URL-safe feed tokens. Never log or share full feed URLs; they contain a credential. The install URL will be `https://your-project.example/stremio/<feed-token>/manifest.json`. The JSON API uses a Bearer token instead. Use private deployment settings appropriate for Stremio access; Vercel's interactive deployment protection can prevent Stremio requests.

See [TorBox mode](/docs/torbox) for cache matching and playback redirects. The API key never appears in stream lists or manifests; the playback redirect target is a TorBox CDN URL that embeds it, as with Torrentio.

## Before deployment

Run `make check`, `make build`, and local fixture tests. Set environment variables in Vercel, not the repository. Disable Git automatic deployments (already configured). Validate a preview with your authorized providers and trusted playback devices before deploying to production.

## Docs project

The Astro/ZueDocs site is a separate Vercel project with Root Directory `docs`. Keep Git auto-deployment disabled. To enable CI deployment, create a project-scoped Vercel token and configure the repository Actions secret `VERCEL_TOKEN` and variables `VERCEL_ORG_ID`, `VERCEL_PROJECT_ID`, and `DOCS_DEPLOY_ENABLED=true`. Do not commit the token or linked project configuration. Run `make docs-install`, `make docs-test`, `make docs-check` locally. The docs workflow builds and deploys static output only when enabled.
