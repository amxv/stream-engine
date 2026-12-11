# Stream Engine

A deterministic stream-ranking engine for Stremio, with a native Go CLI, JSON API and optional TorBox cached playback. Quality comes before seed count.

[Documentation](https://stream-engine.ashray.xyz) · [Self-hosting](https://stream-engine.ashray.xyz/docs/deployment) · [TorBox](https://stream-engine.ashray.xyz/docs/torbox)

- Rank by resolution and playable HDR tier, then IMAX, source, codec and seeds.
- Filter incompatible streams, remove duplicates and explain ranking decisions.
- Self-host a stateless addon using your own authorized upstream providers.

## Quickstart

Requires Go 1.26+.

```sh
git clone https://github.com/amxv/stream-engine
cd stream-engine
make build
./dist/stream-engine explain < tests/fixtures.json
```

No API keys are needed for local ranking. See the [quickstart](https://stream-engine.ashray.xyz/docs/quickstart) for configuration and HTTP usage.

**TorBox security:** Direct playback redirects contain the account API key. Use trusted clients and keep your feed private. See the [security notes](https://stream-engine.ashray.xyz/docs/torbox#security).

For authorized media only. [Apache 2.0](LICENSE).
