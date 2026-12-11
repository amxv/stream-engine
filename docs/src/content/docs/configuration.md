---
title: Configuration
description: Match filters, ranking preferences and HDR capabilities to your device.
order: 2
category: Reference
---
Start with the repository’s `config.example.json`. Edit a local copy and pass it using `--config FILE`. Configuration is versioned and validated against a JSON schema.

Inspect defaults and schema:

```sh
stream-engine schema config
stream-engine config show --effective
```

## Filters

| Field | Default | Purpose |
| --- | --- | --- |
| excludeSources | cam, screener | Ignore unwanted release sources |
| minResolution | null | Optional minimum known resolution |
| minSeeders | 1 | Minimum for P2P or unknown availability; ready streams bypass it |
| maxSizeBytes | null | Optional maximum known file size |
| requireEnglishSubtitles | false | Require trusted positive subtitle evidence |
| allowUnknownSeeders | true | Keep candidates with unknown seed counts |
| allowPending | false | Exclude pending candidates by default |

## Ranking

| Field | Default |
| --- | --- |
| mode | quality |
| preferImax | true |
| preferEnglishSubtitles | true |
| maxResults | 20 |

Quality mode ranks by playable quality tier and deterministic tie-breakers. Seeders mode sorts by seed count instead and omits the Best label.

## Device

| Field | Default | Meaning |
| --- | --- | --- |
| supportsDV | true | Dolby Vision playback |
| supportsHDR10 | true | HDR10 playback |
| supportsHDR10Plus | false | HDR10+ playback |
| maxResolution | 2160 | Maximum supported vertical resolution |

Set these to match your actual display and player. A DV+HDR10 file can fall back to HDR10 on a compatible device without DV; a file with no playable tagged layer is excluded.

## Server

Use `STREAM_CONFIG_JSON` for an optional server-wide JSON configuration. Keep credentials in private environment variables rather than the configuration file. See [deployment](/docs/deployment).
