# Stream Engine

A small, deterministic stream filter and labeler for media you are authorized to access. Node 24+, TypeScript, no database, no LLM, no crawler.

## Quick start

```sh
npm ci
npm run check
npm test
./src/cli.ts --help
./src/cli.ts rank --json < tests/fixtures.json
./src/cli.ts explain --json < tests/fixtures.json
```

The first result is the best eligible quality match; subsequent results are sorted by seed count. IMAX wins an otherwise equal resolution, compatible dynamic range and source comparison. English subtitles are a further tie-breaker. See SPEC.md.

## Configure

Copy config.example.json to config.local.json and edit. Commands default to the documented configuration if no file is passed.

```sh
./src/cli.ts schema config
./src/cli.ts config validate --config config.local.json
./src/cli.ts config show --effective --config config.local.json
./src/cli.ts rank --config config.local.json < tests/fixtures.json
```

## HTTP and Stremio

```sh
npm start
curl http://127.0.0.1:8787/healthz
curl -H 'Content-Type: application/json' --data-binary @tests/fixtures.json http://127.0.0.1:8787/v1/explain
```

Provide operator-authorized upstream Stremio addon base URLs using STREAM_UPSTREAMS (comma-separated; manifest.json suffix accepted). The server calls each upstream stream endpoint, combines results, and ranks them. No upstreams are enabled by default. STREAM_CONFIG selects a config file. HOST defaults to 127.0.0.1; PORT defaults to 8787. Non-loopback binding requires STREAM_API_TOKEN for JSON management endpoints; manifest, stream and health routes remain public for Stremio compatibility, so use a trusted private network or authenticating reverse proxy. Never expose an unrestricted relay publicly. Stremio install URL is the reachable server's /manifest.json. Other add-ons' ordering is controlled by Stremio, not this engine.

## Agent contract

JSON CLI commands read stdin and write stdout; error messages go to stderr. Exit 2 is invalid input/config; exit 1 is internal error. Schemas live in schemas/. Explain excludes raw playback descriptors and identities (which may contain tokens). Candidate IDs supplied by callers must not contain secrets. Rank output includes playback data; treat it as sensitive. HTTP API is documented in SPEC.md.

## Limits

Filename metadata is inferred, never proof of media contents. External subtitle offers are not embedded subtitle evidence. The generic adapter only knows explicitly labeled seeders, filename/description metadata, and structured size. It cannot confirm cache status, actual tracks, bitrates, playback compatibility or IMAX aspect ratio. Device defaults are not measured hardware capabilities. No live upstream or TV is configured by installation.
