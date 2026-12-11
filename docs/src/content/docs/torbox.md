---
title: TorBox
description: Native TorBox cached-stream playback, ranked by Stream Engine, with signed tickets and CDN redirects.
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

Never put the TorBox API key in an upstream URL, a Stremio manifest, a stream list or a log. The only place it reaches a client is the TorBox CDN URL in the playback redirect (see below). Use a distinct API/signing token of 32+ characters. TorBox mode is disabled unless its key is set. Local HTTP is supported only on a loopback origin.

## Discovery and ranking

This mode works like Torrentio's TorBox integration with only cached streams shown, but the order and filters are Stream Engine's.

1. Fetch operator-configured, title-matched candidate metadata.
2. Check up to 1,000 distinct torrent hashes against TorBox's shared cache, with file listings, in concurrent batches of 100.
3. Match the upstream filename to one cached video file: full path first, then unique exact basename. A movie with one unambiguous video file can match without a filename. Series require an exact filename or unique basename.
4. Drop uncached torrents, ambiguous files and anything else without an exact match. No P2P fallback.
5. Mark matched files ready. Zero seeds do not exclude a ready file. Rank with the standard quality-tier order (see [ranking](/docs/ranking)).
6. Return short-lived signed playback URLs. Titles use the same quality labels as other streams, without a TorBox tag. Listing never adds torrents or requests links.

## Playback

The addon issues a signed ticket valid for 12 hours, bound to the torrent hash and exact cached file path. On selection it:

1. Finds a finished, present torrent with that hash in the account, or adds it with `createtorrent` and `add_only_if_cached=true`. TorBox refuses uncached torrents (`DOWNLOAD_NOT_CACHED`, returned as 409), so no download is started. Adding a hash already in the account returns the existing torrent.
2. Re-reads that torrent with fresh account metadata and requires `download_finished` and `download_present`.
3. Re-matches the exact file path. An ambiguous match fails with 404 and no link.
4. Requests a fresh CDN link and returns an HTTP 307 redirect with no body, not a media proxy. The CDN serves video directly to the player.

TorBox CDN links embed the account API key, exactly as the links Torrentio redirects to do. This is an intentional direct-playback trade-off, not a scoped playback credential. Any player, intermediary, or log that captures the redirect target can obtain the account key and potentially access the TorBox account API. Use only trusted devices and clients; do not share your personal feed publicly. Rotate the key in TorBox if a device or log might have exposed it. The addon never writes the CDN URL or the key to a stream list, manifest, ticket, response body, error or log. Treat the ticket itself as a temporary access credential.

A Stremio file index is not assumed to equal a TorBox file ID. No download links are requested during discovery. Adding an already-cached torrent on playback is the only account write: the adapter never queues uncached downloads or removes torrents. An unavailable file or invalid ticket fails closed.

## Agent cache diagnostics

POST `/v1/torbox/cache` with your API Bearer token and a JSON object:

```json
{"hashes":["0000000000000000000000000000000000000000"]}
```

The request accepts up to 500 explicitly supplied v1 info hashes, deduplicates them, and uses bounded 100-hash API batches. A successful result reports per-hash shared cache availability without file listings; it does not check whether a specific file matches. TorBox may cache availability for an hour. API errors are never converted to false cache misses; rate limiting returns a 503 and Retry-After.

## Limitations

Streams depend on TorBox's cache at listing time; a torrent evicted before playback fails with 409 rather than starting a download. It handles torrent-based files only, not Usenet or web downloads. Upstream candidates must already be title/episode matched, and the addon trusts the upstream filename for that episode. Each playback can make up to four TorBox API calls (library list, add, fresh lookup, link), well within the documented 300/min limit.

API references: [TorBox torrents](https://api-docs.torbox.app/docs/torrents), [cache availability](https://api-docs.torbox.app/operations/get_torrent_cached_availability), [request download link](https://api-docs.torbox.app/operations/request_torrent_download_link), [rate limits](https://api-docs.torbox.app/docs/rate-limits).
