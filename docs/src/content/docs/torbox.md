---
title: TorBox
description: Native read-only TorBox library playback, cache diagnostics and private CDN redirects.
order: 5
category: Development
---
## Enable

Set these in the private Vercel project environment or the local process environment:

| Variable | Purpose |
| --- | --- |
| TORBOX_API_KEY | Private TorBox account API key |
| STREAM_PUBLIC_BASE_URL | Actual addon origin, HTTPS in production |
| STREAM_FEED_TOKEN | Private URL-safe Stremio feed credential |
| STREAM_API_TOKEN | Separate private API/signing credential |
| STREAM_UPSTREAMS | Operator-authorized title-matched metadata providers |

Never put the TorBox API key in an upstream URL, a Stremio manifest, a client response or a log. Use a distinct API/signing token of 32+ characters. TorBox mode is disabled unless its key is set. Local HTTP is supported only on a loopback origin.

## Discovery and ranking

1. Fetch operator-configured, title-matched candidate metadata.
2. Read the account's TorBox torrent list using bounded pages (up to 5,000 records).
3. Match the torrent hash and exact video filename against completed, present files. A movie with one unambiguous video file can match without a filename. Series require an exact filename or unique basename.
4. Reject unfinished, missing, ambiguous and non-library entries. No P2P fallback.
5. Mark matched files ready. Zero seeds do not exclude a ready file. Preserve the quality and IMAX tie-breaks; sort the alternatives by seed count.
6. Return short-lived signed playback URLs and compact TB labels.

## Playback

The addon issues a signed ticket valid for 12 hours. On selection, it rechecks the exact TorBox torrent and file ID with fresh account metadata, and requests a new CDN link through the documented API. It returns an HTTP 307 redirect, not a media proxy. The CDN serves video directly to the player. The ticket contains no API key; nevertheless, treat it as a temporary access credential.

A Stremio file index is not assumed to equal a TorBox file ID. No download links are requested during discovery. The adapter never adds, queues, removes or otherwise mutates torrents in the account. An unavailable file or invalid ticket fails closed.

## Agent cache diagnostics

POST `/v1/torbox/cache` with your API Bearer token and a JSON object:

```json
{"hashes":["0000000000000000000000000000000000000000"]}
```

The request accepts up to 500 explicitly supplied v1 info hashes, deduplicates them, and uses bounded 100-hash API batches. A successful result reports per-hash shared cache availability; it is advisory and does not imply account ownership or playback readiness. TorBox may cache availability for an hour. API errors are never converted to false cache misses; rate limiting returns a 503 and Retry-After.

## Limitations

This version is intentionally read-only: it does not import arbitrary shared-cache entries into the account. It handles torrent-based files only, not Usenet or web downloads. Upstream candidates must already be title/episode matched. Actual device playback, CDN selection and provider-specific metadata need a live smoke test after deployment.

API references: [TorBox torrents](https://api-docs.torbox.app/docs/torrents), [cache availability](https://api-docs.torbox.app/operations/get_torrent_cached_availability), [request download link](https://api-docs.torbox.app/operations/request_torrent_download_link).
