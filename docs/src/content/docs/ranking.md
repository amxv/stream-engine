---
title: Ranking and metadata
description: How the first stream is chosen and why alternatives remain seed-sorted.
order: 3
category: Reference
---
First normalize, filter, deduplicate, select the best and cap the final list.

Best-first compares availability, resolution, compatible dynamic range, release source, IMAX, English subtitle evidence, seeds and stable ID in that order. IMAX does not outrank higher resolution or source quality. After selecting the best, sort the rest by seeds and quality ties. Default cap: 20. CAM, screeners and known zero-seed P2P releases are excluded by default.

Display tags include 4K, IMAX, DV, HDR10+, HDR10, HDR and English subtitles. Titles join tags with " · " and start with Best for the pinned result. A stream with no display tags is titled "Unknown quality". Titles never name the debrid provider. Eng subs? means inferred, not confirmed. English audio is not evidence of subtitles. Explicit media/provider metadata overrides filename inference. Generic HDR requires an HDR10-capable device. Device capability defaults are illustrative. Unknown metadata is not proof of absence.

Deduplicate exact torrent hash + file index, exact URL, or explicit identity. Never sum seed counts. Full deterministic contract is in SPEC.md at the project root.
