---
title: How ranking works
description: Understand quality tiers, tie-breakers, filtering and display labels.
order: 1
category: Reference
---
Stream Engine prioritizes playable quality rather than raw popularity. It first normalizes metadata, filters ineligible streams, deduplicates, sorts and caps the list.

## Quality tiers

Ready streams and P2P streams with positive seed counts are preferred when selecting the best eligible stream. The quality order is:

| Rank | Quality |
| --- | --- |
| 1 | 4K Dolby Vision + HDR10 |
| 2 | 4K Dolby Vision + HDR |
| 3 | 4K Dolby Vision |
| 4 | 4K HDR10 |
| 5 | 4K HDR |
| 6 | 4K SDR or unknown HDR |
| 7 | 1080p |
| 8 | 720p |
| 9 | Lower resolutions, then unknown |

8K ranks above 4K when the device supports it. HDR only splits tiers at 4K and above; HDR10+ counts as HDR10. Only device-compatible layers contribute: DV + HDR10 becomes the HDR10 tier on a display without DV support.

## Within a tier

Tie-breakers are applied in order:

1. IMAX release designation (if preferred).
2. Source: Remux, BluRay/BDRip, WEB-DL, then other sources.
3. Codec: HEVC, AVC, then other or unknown.
4. Seed count.
5. English subtitle evidence (if preferred), then stable ID.

For example, a 4K DV/HDR10 stream with 40 seeds ranks above a 1080p stream with 1,700 seeds. IMAX cannot lift a lower resolution into a higher tier.

## Filtering and deduplication

By default, CAM, screeners, pending releases and known zero-seed P2P streams are excluded. Ready streams bypass the seed minimum. Incompatible device formats are excluded.

Duplicate candidates are matched using explicit identity, torrent hash + file index, or exact URL. Seed counts are never summed. The default result cap is 20.

Change these settings in [configuration](/docs/configuration). Set ranking mode to `seeders` for seed-count ordering without a Best label.

## Labels

| Label | Meaning |
| --- | --- |
| Best | First result in quality mode |
| IMAX | Release designation, not a measured aspect ratio |
| DV / HDR10 / HDR10+ | Dynamic-range metadata |
| Eng subs | Trusted positive subtitle evidence |
| Eng subs? | Filename-inferred English subtitles |
| Unknown quality | No known display tags |

Structured provider metadata takes precedence over filename inference. English audio does not imply English subtitles, and unknown metadata is not proof that a feature is absent.

See [SPEC.md](https://github.com/amxv/stream-engine/blob/main/SPEC.md) for exact comparison and parsing semantics.
