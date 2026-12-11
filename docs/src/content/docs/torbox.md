---
title: TorBox cached playback
description: List only matching cached files and stream directly from TorBox.
order: 3
category: Setup
---
TorBox mode is optional. It shows only upstream candidates that TorBox has already cached and that can be matched to a video file. Stream Engine controls the ranking; TorBox handles playback.

## Enable TorBox

Set the standard [addon environment variables](/docs/deployment), then add:

| Variable | Value |
| --- | --- |
| `TORBOX_API_KEY` | Your private TorBox account API key |
| `STREAM_PUBLIC_BASE_URL` | Your addon origin, such as `https://your-addon.example` |

Use a distinct `STREAM_API_TOKEN` of at least 32 characters. In production the origin must be HTTPS; loopback HTTP is supported for local testing.

## Security

**TorBox CDN playback URLs contain your account API key.** This is an intentional direct-playback trade-off: the player receives the URL in an HTTP redirect, and anyone who captures it could potentially use your account API.

- Only use trusted players and devices.
- Keep feed URLs, playback tickets and CDN URLs private.
- Never include the key in upstream URLs or logs.
- Rotate the TorBox key if you suspect exposure.

Stream Engine does not intentionally log CDN URLs or expose the key in manifests, stream lists, tickets, response bodies or errors.

## How it works

**When browsing:**

1. Fetch title-matched stream metadata from your configured upstreams.
2. Check torrent hashes against the TorBox cache.
3. Match an exact cached video file and discard uncached or ambiguous candidates.
4. Rank the remaining streams by [quality](/docs/ranking). Cached files are eligible even with zero seeds.

Browsing does not add torrents to your account or request download links.

**When playing:**

1. Validate the signed playback ticket (valid for 12 hours).
2. Find the cached torrent in your TorBox account or add it with `add_only_if_cached=true`.
3. Recheck that the torrent is present and finished, and match the exact file.
4. Request a fresh CDN link and return an HTTP 307 redirect.

Video goes directly from TorBox to the player. Stream Engine does not proxy media or queue uncached downloads.

## Cache diagnostics

The authenticated API provides shared cache availability for up to 500 supplied v1 torrent hashes.

```sh
curl -X POST "https://your-addon.example/v1/torbox/cache" \
  -H "Authorization: Bearer $STREAM_API_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"hashes":["0000000000000000000000000000000000000000"]}'
```

This example uses a placeholder hash. The endpoint checks cache availability, not exact file matches. Rate limiting returns 503 with Retry-After.

## Matching rules and limitations

- Full path matches take precedence over unique exact basenames. A movie with a single unambiguous video file can match without a filename; series need a filename match.
- Listing checks up to 1,000 distinct hashes in batches of 100.
- If a torrent is evicted before playback, the request fails with 409. There is no uncached or P2P fallback.
- An ambiguous or unavailable file fails closed; the addon never assumes an upstream file index equals a TorBox file ID.
- Torrent files only; Usenet and web downloads are not supported.

For the full contract, see [SPEC.md](https://github.com/amxv/stream-engine/blob/main/SPEC.md).
