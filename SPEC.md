# Stream Engine v1 — implemented contract

## Scope
Pure processing of already title/episode-matched candidates, plus a thin HTTP/Stremio relay to operator-configured providers. No indexing, fetching media bytes or inference models. The public Torrentio filter/sort implementation and AIOStreams' lexicographic sorter inspired the design. References:
- https://github.com/TheBeastLT/torrentio-scraper/blob/master/addon/lib/filter.js
- https://github.com/TheBeastLT/torrentio-scraper/blob/master/addon/lib/sort.js
- https://github.com/Viren070/AIOStreams/blob/main/packages/core/src/streams/sorter.ts
- https://github.com/Viren070/parse-torrent-title

## Pipeline
Validate input -> normalize -> filter -> deduplicate -> select best -> sort remainder -> cap -> format. CLI and JSON HTTP validate inputs; typed library rank assumes validated candidates. Stable IDs must be unique for JSON inputs. Candidate and config JSON schemas are authoritative for accepted types.

## Metadata
Resolution 4320/2160/1080/720/480/null. Dynamic range is an array of dv, hdr10plus, hdr10, hdr, sdr; empty means unknown. Source enum: unknown,dvd,hdtv,webrip,webdl,bluray,remux,cam,screener. IMAX and English subtitles: yes/no/unknown. Availability: ready/p2p/pending/unavailable/unknown. Seed count and byte size are nonnegative integers or null. Structured metadata overrides release-name inference; explicit null overrides an inferred resolution. The native Go parser strips the supplied title prefix, or uses the first year/resolution marker (including an immediately preceding IMAX tag). Strict suffix tokens identify release tags. This intentionally replaces the TypeScript parser dependency; filenames without an identifiable suffix may remain unknown. Prefer supplying a known title for films whose names look like technical tags. Explicit English track codes en/eng/English or regional variants establish subtitles; a complete track list with no English establishes no. Explicit filename English subtitle claims remain inferred. Provider may specify subtitleEvidence as probe, provider, filename, unknown. Generic adapter does not assert embedded subtitles from Stremio external subtitle objects. Evidence per field is exposed. Unknown is not equivalent to no. IMAX is release designation, not measured aspect ratio.

## Defaults and filtering
config.example.json contains every default. Exclude CAM and screener, mismatches and samples/extras, unsupported explicit resolution or HDR format, unavailable and (unless enabled) pending streams, known P2P/unknown availability seed counts below 1, known excessive sizes, and missing minimum resolution when requested. Ready streams bypass seed limits. Unknown seed counts allowed by default. Optional English subtitle requirement accepts trusted positive claims only. No silent hard-filter relaxation. No seed-count truncation before best selection. Unlike Torrentio's threshold-based 5/50 heuristic, this version uses a clear minimum and final cap (20); it preserves the best eligible release.

## Ranking
Select the best from ready or positively seeded P2P before uncertain candidates. Pending ranks below unknown. Compare descending resolution (null 0), compatible dynamic-range key (DV with compatible explicit HDR fallback 6, DV 5, HDR10+ 4, HDR10 3, generic HDR on HDR10-capable device 2, SDR or unknown 1, incompatible -1), source (remux 6, bluray 5, webdl 4, webrip 3, hdtv 2, dvd 1, unknown 0, screener -1, cam -2), IMAX preference (yes 1), English subtitle preference (trusted yes 2, filename yes 1, other 0), known seeds (null -1), then bytewise ascending ID. Both preferences can be disabled. In best-then-seeders mode pin the first result and sort all others by seed count, then quality key and ID. Quality mode sorts the full list by best comparator. Seeders mode sorts all by seed count then quality; no Best label. Always limit last.

Deduplication uses explicit identity, otherwise exact torrent hash + file index, otherwise exact URL, otherwise ID. Keep the best eligible representative. Distinct file indexes are not merged; counts are not summed. No cross-provider evidence merge in v1.

## Labels
4K/8K/1080p etc, IMAX, DV, HDR10+, HDR10, HDR (generic suppressed if more specific HDR is present), Eng subs or Eng subs? (unverified). Stream name contains visual tags; description contains subtitle/source/size/seeds and filename. Preserve original playback descriptor fields, proxy headers, subtitles, and behaviorHints; replace display name/description and add known filename/size hints. Best is first only inside this addon response. Unknown fields do not get positive labels.

## Interfaces
CLI: schema config|candidate; config validate|show [--effective] [--config FILE]; parse|rank|explain [--json] [--config FILE]. Parse takes one candidate, rank/explain take an array. All return JSON; rank includes formatted streams; explain includes version, selectedId, comparison reason against next-best candidate, per-result rank/key/evidence/availability, exclusions with reason codes, warnings and effective config; it intentionally omits playback and identity. Unknown options are not a supported API. HTTP GET /healthz, /v1/schema, /manifest.json; POST /v1/parse, /v1/rank, /v1/explain; GET /stream/:type/:id.json (IMDb movies or series episodes). Vercel and non-loopback serving require separate feed and API tokens (32+ characters). Feed routes are /stremio/:token/manifest.json and /stremio/:token/stream/:type/:id.json; management routes require Bearer authentication. Loopback testing allows unconfigured tokens. No credentials in logs. Management bodies are capped at 2 MB; upstream bodies at 4 MB and providers at eight. Upstream timeout eight seconds; partial successful providers are accepted, all failed providers yield 502, no providers 503. Generic upstream adapter is not a debrid cache detector. Configure upstreams privately. No ongoing service installed by default.

## Acceptance
Run make check and make build. Tests verify promotion, ordering, ties, format detection, subtitle evidence, device compatibility, deduplication, preservation, and adapter behavior. Tests use synthetic candidates. The Go port exactly matches the TypeScript explain fixture; parser edge-case parity is not exhaustive.

## Deployment shape
Single Vercel Go Function in api/stream.go imports public pkg/server, dispatching rewritten query routes like Stremio Catalog MCP. Environment-only config; no writable filesystem or persistent state required. Git automatic deployment disabled. See docs deployment guide.


## TorBox provider mode
An optional TORBOX_API_KEY activates a read-only account-library adapter. Require a distinct API token of at least 32 characters and STREAM_PUBLIC_BASE_URL (HTTPS in production). The adapter accepts only valid 40-hex torrent hashes already matched to the requested title by configured upstreams. It reads the account's existing torrent list in pages of 1000, bounded to five pages, and matches only entries with both download_finished and download_present. Match full filename path first, then unique exact basename; single-video fallback for movies only when a filename is absent. Use actual TorBox file IDs, never upstream file indexes. A matching file becomes ready, bypasses seed minimums, carries actual size, and gets a TB label. Quality and fallback ordering are unchanged. No uncached or P2P fallback, and no account mutations.

Playback uses a 12-hour HMAC ticket signed with server credentials, bound to hash, torrent ID and file ID. On GET/HEAD, verify ticket, recheck exact account torrent and file, then request a fresh HTTPS CDN link and redirect with 307. Never expose the TorBox API key, raw upstream credentials or P2P playback descriptor. No CDN link generation during browsing and no video proxy.

Authenticated POST /v1/torbox/cache accepts up to 500 explicitly supplied valid hashes; deduplicate and batch up to 100 per read. A successful lookup returns shared cache metadata, not proof of account readiness. Errors fail closed, with 503 and Retry-After for rate limits. No persistent cache or jobs; rely on TorBox's documented cache. No live credentials or deployment used during development.
