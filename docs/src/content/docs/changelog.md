---
title: Changelog
description: Stream Engine development history.
order: 99
category: Distribution
---
## Unreleased
- Streams are ordered by quality tier (4K DV + HDR10 > 4K DV + HDR > 4K DV > 4K HDR10 > 4K HDR > 4K > 1080p > 720p > unknown), then IMAX, source (Remux > BluRay/BDRip > WEB-DL > other), codec (HEVC > AVC > other) and seeds within a tier. The `best-then-seeders` mode is removed; `quality` is the default. Candidates gain a `codec` field. HDR10+ (including HDR10P tags) plays as HDR10. Explicit resolutions beat UHD/4K aliases (UHD BluRay 1080p is 1080p); BD-Remux and UHDRemux are Remux, and a bare WEB tag is WEB-DL.
- Stream titles no longer show a TB tag; streams without quality tags are titled "Unknown quality".
- TorBox mode lists TorBox-cached torrents (like Torrentio) in our ranking order; playback adds the cached torrent on demand and redirects to its CDN link.
- Native TorBox exact-file matching, zero-seed-ready ranking and lazy signed CDN playback.
- Authenticated batched TorBox cache diagnostics.
- Native Go port of the TypeScript ranking engine.
- Token-protected Vercel-compatible Stremio adapter and JSON CLI.
- ZueDocs guides and schema validation.
- Public source repository; native release binaries are available once a version is tagged.
