---
title: Configuration
description: Match filters, ranking preferences and HDR capabilities to your device.
order: 4
category: Reference
---
Use `config.example.json` in the repository as a complete starting point. Configuration is versioned and validated against the JSON schema. Print the schema with:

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

The device fields are `supportsDV`, `supportsHDR10`, `supportsHDR10Plus`, and `maxResolution`. Set these to match your actual display and player. A DV+HDR10 file can fall back to HDR10 on a compatible device without DV; a file with no playable tagged layer is excluded.

## Server

Use `STREAM_CONFIG_JSON` for an optional server-wide JSON configuration. Keep credentials in private environment variables rather than the configuration file. See [deployment](/docs/deployment).
