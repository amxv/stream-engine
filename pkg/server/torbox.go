package server

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/amxv/stream-engine/pkg/engine"
	"github.com/amxv/stream-engine/pkg/torbox"
)

const ticketTTL = 12 * time.Hour
const maxTicket = 4096

// A locator binds a playback ticket to one torrent hash and one exact file
// path from TorBox's file listing. Account torrent and file IDs are resolved
// at playback time, never taken from an upstream index.
type locator struct {
	Hash    string `json:"h"`
	Name    string `json:"n"`
	Expires int64  `json:"e"`
}

func (h *Handler) mac(payload string) []byte {
	m := hmac.New(sha256.New, []byte(h.APIToken+"\x00"+h.TorBox.Key))
	m.Write([]byte("stream-engine/torbox/v2\x00"))
	m.Write([]byte(payload))
	return m.Sum(nil)
}
func (h *Handler) ticket(l locator) string {
	b, _ := json.Marshal(l)
	p := base64.RawURLEncoding.EncodeToString(b)
	return p + "." + base64.RawURLEncoding.EncodeToString(h.mac(p))
}
func (h *Handler) verify(ticket string) (locator, bool) {
	var l locator
	if h.TorBox == nil || len(h.APIToken) < 32 || len(ticket) > maxTicket {
		return l, false
	}
	p, s, ok := strings.Cut(ticket, ".")
	if !ok {
		return l, false
	}
	sig, e := base64.RawURLEncoding.DecodeString(s)
	if e != nil || !hmac.Equal(sig, h.mac(p)) {
		return l, false
	}
	b, e := base64.RawURLEncoding.DecodeString(p)
	if e != nil || json.Unmarshal(b, &l) != nil {
		return l, false
	}
	now := time.Now().Unix()
	return l, torbox.Hash(l.Hash) != "" && l.Name != "" && l.Expires > now && l.Expires <= now+int64(ticketTTL/time.Second)
}

// Convert title-matched upstream torrents to exact files that TorBox has in
// its shared cache, as Torrentio's TorBox mode lists cached streams. Uncached
// torrents and ambiguous file matches are dropped; there is no P2P fallback.
func (h *Handler) torboxCandidates(ctx context.Context, input []engine.Candidate, typ string) ([]engine.Candidate, error) {
	hashes := []string{}
	seen := map[string]bool{}
	for _, c := range input {
		raw, _ := c.Playback["infoHash"].(string)
		// Bound one lookup; upstream order decides which hashes are checked.
		if hash := torbox.Hash(raw); hash != "" && !seen[hash] && len(hashes) < torbox.MaxCacheHashes {
			seen[hash] = true
			hashes = append(hashes, hash)
		}
	}
	out := []engine.Candidate{}
	if len(hashes) == 0 {
		return out, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	cached, e := h.TorBox.Cached(ctx, hashes, true)
	if e != nil {
		return nil, e
	}
	for _, c := range input {
		raw, _ := c.Playback["infoHash"].(string)
		hash := torbox.Hash(raw)
		entry, ok := cached[hash]
		if !ok {
			continue
		}
		// Do not trust an upstream file index to identify the TorBox file.
		f, ok := torbox.MatchFile(entry.Files, c.Filename, typ == "movie")
		if !ok {
			continue
		}
		name := f.Name
		if name == "" {
			name = f.ShortName
		}
		short := f.ShortName
		if short == "" {
			short = path.Base(strings.ReplaceAll(name, "\\", "/"))
		}
		l := locator{Hash: hash, Name: name, Expires: time.Now().Add(ticketTTL).Unix()}
		ticket := h.ticket(l)
		if len(ticket) > maxTicket {
			continue
		}
		// Only carry neutral playback hints; never send upstream P2P fields,
		// authentication headers, or an external provider's playback URL.
		hints := map[string]any{"filename": short, "videoSize": f.Size}
		if upstream, ok := c.Playback["behaviorHints"].(map[string]any); ok {
			if group, ok := upstream["bingeGroup"].(string); ok && group != "" && len(group) <= 256 {
				hints["bingeGroup"] = group
			}
		}
		c.Filename = short
		if c.Description == "" {
			c.Description = entry.Name
		}
		c.Playback = map[string]any{"url": h.PublicBase + "/torbox/play/" + ticket, "behaviorHints": hints}
		c.Availability = "ready"
		c.DebridProvider = "torbox"
		c.SizeBytes = &f.Size
		c.Identity = "torbox:" + hash + ":" + name
		out = append(out, c)
	}
	return out, nil
}

// accountTorrent returns fresh account metadata for the hash, adding the
// torrent from TorBox's cache when the account does not have it ready. TorBox
// refuses to add uncached torrents, so this never starts a download. The
// library list can be up to ten minutes stale, so a listed entry counts only
// if a fresh lookup confirms it.
func (h *Handler) accountTorrent(ctx context.Context, hash string) (torbox.Torrent, error) {
	library, e := h.TorBox.Library(ctx)
	if e != nil {
		return torbox.Torrent{}, e
	}
	for _, t := range library {
		if torbox.Hash(t.Hash) == hash && t.Finished && t.Present && t.ID != nil && *t.ID >= 0 {
			if fresh, e := h.TorBox.Torrent(ctx, *t.ID); e == nil && ready(fresh, hash) {
				return fresh, nil
			}
			break
		}
	}
	id, e := h.TorBox.Add(ctx, hash)
	if e != nil {
		return torbox.Torrent{}, e
	}
	return h.TorBox.Torrent(ctx, id)
}
func ready(t torbox.Torrent, hash string) bool {
	return t.Finished && t.Present && torbox.Hash(t.Hash) == hash
}
func torboxFail(w http.ResponseWriter, e error) {
	var api torbox.APIError
	if errors.As(e, &api) && api.Status == 429 {
		w.Header().Set("Retry-After", "30")
		fail(w, 503, "TORBOX_RATE_LIMITED")
		return
	}
	if errors.As(e, &api) && api.Code == "DOWNLOAD_NOT_CACHED" {
		fail(w, 409, "TORBOX_NOT_CACHED")
		return
	}
	fail(w, 502, "TORBOX_UNAVAILABLE")
}
func (h *Handler) playTorBox(w http.ResponseWriter, r *http.Request, ticket string) {
	if r.Method != "GET" && r.Method != "HEAD" {
		fail(w, 405, "METHOD_NOT_ALLOWED")
		return
	}
	l, ok := h.verify(ticket)
	if !ok {
		fail(w, 401, "INVALID_PLAYBACK_TICKET")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	t, e := h.accountTorrent(ctx, l.Hash)
	if e != nil {
		torboxFail(w, e)
		return
	}
	if !ready(t, l.Hash) {
		fail(w, 409, "TORBOX_FILE_NOT_READY")
		return
	}
	// Re-match the exact path in the account torrent; ambiguity fails closed.
	f, ok := torbox.MatchFile(t.Files, l.Name, false)
	if !ok || f.ID == nil || *f.ID < 0 {
		fail(w, 404, "TORBOX_FILE_NOT_FOUND")
		return
	}
	link, e := h.TorBox.DownloadLink(ctx, *t.ID, *f.ID)
	if e != nil {
		torboxFail(w, e)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	// The CDN URL embeds the TorBox key (as with Torrentio's TorBox mode). It
	// goes only to the player in this Location header: never logged, stored,
	// listed, or written to a body. http.Redirect would add an HTML body.
	w.Header().Set("Location", link)
	w.WriteHeader(http.StatusTemporaryRedirect)
}
func (h *Handler) cacheTorBox(w http.ResponseWriter, r *http.Request) {
	if h.TorBox == nil {
		fail(w, 503, "TORBOX_NOT_CONFIGURED")
		return
	}
	b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	var input struct {
		Hashes []string `json:"hashes"`
	}
	if e != nil || json.Unmarshal(b, &input) != nil || len(input.Hashes) == 0 || len(input.Hashes) > 500 {
		fail(w, 400, "INVALID_INPUT")
		return
	}
	seen := map[string]bool{}
	hashes := []string{}
	for _, raw := range input.Hashes {
		hash := torbox.Hash(raw)
		if hash == "" {
			fail(w, 400, "INVALID_HASH")
			return
		}
		if !seen[hash] {
			seen[hash] = true
			hashes = append(hashes, hash)
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	cached, e := h.TorBox.Cached(ctx, hashes, false)
	if e != nil {
		torboxFail(w, e)
		return
	}
	type result struct {
		Hash   string `json:"hash"`
		Cached bool   `json:"cached"`
	}
	out := []result{}
	for _, hash := range hashes {
		_, ok := cached[hash]
		out = append(out, result{hash, ok})
	}
	reply(w, 200, map[string]any{"provider": "torbox", "results": out, "scope": "shared_cache_metadata", "playabilityConfirmed": false})
}
