# AGENTS.md

Stream Engine is a native Go CLI and stateless stream-ranking addon. Read SPEC.md first.

- Keep pkg/engine pure and deterministic. Never fetch media or infer subtitles from audio language. Preserve raw playback fields; explanations must not contain playback descriptors or identities.
- pkg/server serves the same HTTP routes for local CLI and Vercel. api/stream.go imports the shared server package. Protect private feed and API routes; never log token-bearing URLs.
- No deployments, provisioning, remote pushes, release tags or live upstream configuration without explicit user approval. No database.
- TorBox mode lists only torrents TorBox reports as cached, like Torrentio's TorBox mode, ranked by our engine. The only account write is adding an already-cached torrent on playback with add_only_if_cached; never queue uncached downloads or delete torrents. Before issuing a link require download_finished and download_present on the account torrent, never infer file ID from an upstream index, and never issue links for ambiguous matches. TorBox keys stay server-side except in the TorBox CDN URL used as the playback redirect target: use signed expiring playback tickets, and never log, store or list the key, CDN URLs or token-bearing URLs.
- Update JSON schemas, example configuration, tests, SPEC.md and ZueDocs when changing contracts.
- Preserve the direct-distribution release, installer and upgrade contracts.

## Local commands

- `make check` (Go formatting, tests, vet)
- `make build` / `make build-all`
- `make install-local`
- `make docs-install` / `make docs-test` / `make docs-check`

## Documentation and release

Keep docs under `docs/` and use synthetic examples. The docs workflow filters
changes to `docs/**` and deploys only if opted in on main. Keep Vercel Git
auto-deployment disabled and never print deployment credentials. See
CONTRIBUTORS.md and the deployment guide for setup.

Release tags use `v*` and publish six native binaries plus SHA256SUMS.
Keep the installer, upgrade and auto-update asset naming contract intact.
Update the changelog and run the checks before tagging. Do not publish tags
or deploy without maintainer approval.
