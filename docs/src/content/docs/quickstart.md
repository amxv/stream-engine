---
title: Quickstart
description: Build the CLI, inspect a synthetic stream list, and start the local JSON API.
order: 1
category: Start
---
## 1. Build from source

Go 1.26 or later is required. Bun is only needed to work on the documentation site.

```sh
git clone https://github.com/amxv/stream-engine
cd stream-engine
make check
make build
./dist/stream-engine --help
```

## 2. Try the ranking engine

```sh
./dist/stream-engine rank < tests/fixtures.json
./dist/stream-engine explain < tests/fixtures.json
```

The included fixture is synthetic. No providers or keys are needed. The best eligible 4K IMAX DV/HDR10 release ranks ahead of higher-seeded lower-quality releases. The explain command shows normalized evidence, exclusions and tie-breakers without returning playback credentials.

## 3. Customize device capabilities

Copy the example config and edit the device and filter fields to match your playback device.

```sh
cp config.example.json config.local.json
./dist/stream-engine config validate --config config.local.json
./dist/stream-engine rank --config config.local.json < tests/fixtures.json
```

The defaults are illustrative, not measured device capabilities. See [ranking](/docs/ranking) and the [command reference](/docs/command-reference).

## 4. Run the local HTTP API

```sh
./dist/stream-engine serve --listen 127.0.0.1:8787
```

From another terminal:

```sh
curl http://127.0.0.1:8787/healthz
curl -H 'Content-Type: application/json' \
  --data-binary @tests/fixtures.json \
  http://127.0.0.1:8787/v1/explain
```

Loopback mode supports unauthenticated local testing; non-loopback deployments require private credentials. No upstream is configured by default.

## 5. Set up your own addon

Configure only upstream providers and media you are authorized to use. Follow the [deployment guide](/docs/deployment) for the private service and [TorBox guide](/docs/torbox) for optional cached playback. The public documentation site is not an addon service and has no personal feed or API keys.
