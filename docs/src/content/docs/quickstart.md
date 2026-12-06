---
title: Quickstart
description: Build and run Stream Engine locally.
order: 1
category: Start
---
## Build

Go 1.26 or later is required.

```sh
make check
make build
./dist/stream-engine --help
./dist/stream-engine explain < tests/fixtures.json
```

The fixture uses synthetic release metadata. Its best eligible release is 4K IMAX DV/HDR10 even with fewer seeds. The other 4K DV/HDR10 releases follow by seeds, then the 1080p release.

## Configure

Copy `config.example.json` to `config.local.json`. Use `--config config.local.json` on commands. See [command reference](/docs/command-reference) and [ranking](/docs/ranking).

Run `./dist/stream-engine serve` for local HTTP testing. No upstream is configured by default.
