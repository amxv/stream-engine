# Stream Engine

A small native Go CLI and stateless Stremio stream-ranking addon for media you are authorized to access. Streams are ordered by quality tier (4K DV + HDR10 down to 720p, unknown last), then IMAX, source, codec and seeds within a tier.

## Local development

Requires Go 1.26 or newer. Node/Bun is only needed for the separate ZueDocs site and template tooling.

```sh
make check
make build
./dist/stream-engine --help
./dist/stream-engine rank < tests/fixtures.json
./dist/stream-engine explain < tests/fixtures.json
./dist/stream-engine serve
```

Use `config.example.json` or `schema config` to discover the configuration. Supply `--config FILE` for local commands. Standard input/output is JSON for parse/rank/explain, with exit code 2 for invalid input. See [SPEC.md](SPEC.md) for exact semantics.

## Server

`pkg/engine` is pure processing; `pkg/server` shares HTTP routing and provider adaptation between the CLI and Vercel. `api/stream.go` is the only production Go Function. No database, background jobs, or remote state.

```sh
./dist/stream-engine serve --listen 127.0.0.1:8787
curl http://127.0.0.1:8787/healthz
curl -H 'Content-Type: application/json' --data-binary @tests/fixtures.json http://127.0.0.1:8787/v1/explain
```

By default the server has no upstreams. Supply authorized upstream base URLs in `STREAM_UPSTREAMS`. See `.env.example` (load values explicitly into the process environment). Local loopback defaults permit unauthenticated requests for testing. Non-loopback and Vercel require separate feed and API tokens of at least 32 characters. No credentials belong in the repository.

## Deployment

Root Vercel project: Framework Other, repository root, single Go Function. Set `STREAM_FEED_TOKEN`, `STREAM_API_TOKEN`, `STREAM_UPSTREAMS`, and optionally `STREAM_CONFIG_JSON` in the project environment. Stremio manifest path: `/stremio/<feed-token>/manifest.json`. JSON API uses bearer authentication. Automatic Vercel Git deployments are disabled by configuration. See the [deployment guide](docs/src/content/docs/deployment.md).

Separate docs project: Root Directory `docs`, Astro framework, ZueDocs site with Markdown routes. Docs deployment is opt-in via `DOCS_DEPLOY_ENABLED=true`; see the deployment guide for setup.

```sh
make docs-install
make docs-test
make docs-check
```

## Limitations

The native parser uses conservative release-suffix patterns rather than the original TypeScript parser library. Filename metadata is inferred; actual embedded subtitle tracks and IMAX aspect ratio require trusted provider metadata. Generic URL streams do not imply confirmed cached playback. Device defaults are not measured TV capabilities. The first result is first within this addon's response, not necessarily above other installed addons.

## TorBox mode

Set `TORBOX_API_KEY` and `STREAM_PUBLIC_BASE_URL` to enable the native TorBox adapter. Configure a distinct private API token as well as the private feed token. Like Torrentio's TorBox mode, it lists the upstream torrents that TorBox reports as cached, matched to an exact video file. Uncached torrents, ambiguous files and P2P streams are dropped.

The order is ours, not Torrentio's: the same quality-tier ranking applies, and cached TorBox files bypass seeder minimums, including zero seeders. The addon returns short-lived signed playback URLs. When one is selected, the addon finds the torrent in your account or adds it from TorBox's cache (`add_only_if_cached`, so no download is ever started), re-verifies the exact file, and redirects to a fresh TorBox CDN link. No video bytes pass through Vercel.

**Security:** TorBox CDN redirects contain the account API key. Any player, device, proxy or log that captures the redirect URL can obtain the key and potentially use the account API. Only share feed URLs and playback tickets with trusted clients. Do not expose a personal key through a shared public instance; rotate it if exposed. The addon does not intentionally log or include the key in stream lists or manifests.

See [TorBox guide](docs/src/content/docs/torbox.md) for configuration, cache diagnostics and limitations.
