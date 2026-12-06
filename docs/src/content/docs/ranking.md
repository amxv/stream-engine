---
title: Ranking and metadata
description: How streams are ordered by quality tier, IMAX, source, codec and seeds.
order: 3
category: Reference
---
First normalize, filter, deduplicate, sort and cap the final list. The first stream is labelled Best.

Playable streams (ready, or P2P with known seeds) come before uncertain ones. Then streams are ordered by quality tier, best first:

1. 4K DV + HDR10 (HDR10+ counts as HDR10)
2. 4K DV + HDR
3. 4K DV
4. 4K HDR10
5. 4K HDR
6. 4K
7. 1080p
8. 720p
9. Lower resolutions, then unknown resolution last

8K, when the device allows it, sorts above 4K with the same dynamic-range tiers. Dynamic range only splits 4K and above. A tier counts only layers the device can play: on a device without DV, a DV + HDR10 release is in the 4K HDR10 tier.

Within a tier:

1. IMAX first (disable with `preferImax: false`). IMAX never lifts a stream into a better tier.
2. Source: BD Remux > BluRay/BDRip > WEB-DL > everything else (WEBRip, HDTV, DVD, unknown).
3. Codec: x265/H.265/HEVC > x264/H.264/AVC > other or unknown.
4. Seeds, most first.
5. English subtitle evidence, then stable ID.

Set `ranking.mode` to `seeders` to sort purely by seed count instead (no Best label). Default cap: 20. CAM, screeners and known zero-seed P2P releases are excluded by default.

Display tags include 4K, IMAX, DV, HDR10+, HDR10, HDR and English subtitles. Titles join tags with " · " and start with Best for the first result. A stream with no display tags is titled "Unknown quality". Titles never name the debrid provider. Eng subs? means inferred, not confirmed. English audio is not evidence of subtitles. Explicit media/provider metadata overrides filename inference. Generic HDR requires an HDR10-capable device. Device capability defaults are illustrative. Unknown metadata is not proof of absence.

Deduplicate exact torrent hash + file index, exact URL, or explicit identity. Never sum seed counts. Full deterministic contract is in SPEC.md at the project root.
