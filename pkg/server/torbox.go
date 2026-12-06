package server

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/amxv/stream-engine/pkg/engine"
	"github.com/amxv/stream-engine/pkg/torbox"
)

const ticketTTL = 12 * time.Hour

type locator struct {
	TorrentID int64  `json:"t"`
	FileID    int64  `json:"f"`
	Hash      string `json:"h"`
	Expires   int64  `json:"e"`
}

func (h *Handler) mac(payload string) []byte {
	m := hmac.New(sha256.New, []byte(h.APIToken+"\x00"+h.TorBox.Key))
	m.Write([]byte("stream-engine/torbox/v1\x00"))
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
	if h.TorBox == nil || len(h.APIToken) < 32 || len(ticket) > 1024 {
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
	return l, l.TorrentID >= 0 && l.FileID >= 0 && torbox.Hash(l.Hash) != "" && l.Expires > now && l.Expires <= now+int64(ticketTTL/time.Second)
}

// Convert title-matched upstream metadata to the exact completed files in the
// user's existing TorBox library. Never fall back to a P2P stream in this mode.
func (h *Handler) torboxCandidates(ctx context.Context, input []engine.Candidate, typ string) ([]engine.Candidate, error) {
	hashes := map[string]bool{}
	for _, c := range input {
		if raw, ok := c.Playback["infoHash"].(string); ok {
			if hash := torbox.Hash(raw); hash != "" {
				hashes[hash] = true
			}
		}
	}
	out := []engine.Candidate{}
	if len(hashes) == 0 {
		return out, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	library, e := h.TorBox.Library(ctx)
	if e != nil {
		return nil, e
	}
	byHash := map[string][]torbox.Torrent{}
	for _, t := range library {
		hash := torbox.Hash(t.Hash)
		if hashes[hash] && t.Finished && t.Present && t.ID != nil && *t.ID >= 0 {
			byHash[hash] = append(byHash[hash], t)
		}
	}
	for _, c := range input {
		raw, _ := c.Playback["infoHash"].(string)
		hash := torbox.Hash(raw)
		// Do not trust an upstream file index to identify the TorBox file.
		for _, t := range byHash[hash] {
			f, ok := torbox.MatchFile(t.Files, c.Filename, typ == "movie")
			if !ok {
				continue
			}
			l := locator{TorrentID: *t.ID, FileID: *f.ID, Hash: hash, Expires: time.Now().Add(ticketTTL).Unix()}
			// Only carry neutral playback hints; never send upstream P2P fields,
			// authentication headers, or an external provider's playback URL.
			hints := map[string]any{"filename": f.Name, "videoSize": f.Size}
			if f.Name == "" {
				hints["filename"] = f.ShortName
			}
			filename, _ := hints["filename"].(string)
			c.Filename = filename
			if c.Description == "" {
				c.Description = t.Name
			}
			c.Playback = map[string]any{"url": h.PublicBase + "/torbox/play/" + h.ticket(l), "behaviorHints": hints}
			c.Availability = "ready"
			c.DebridProvider = "torbox"
			c.SizeBytes = &f.Size
			if c.Seeders == nil && t.Seeders != nil && *t.Seeders >= 0 {
				c.Seeders = t.Seeders
			}
			c.Identity = fmt.Sprintf("torbox:%d:%d", *t.ID, *f.ID)
			// The same source can be in the library more than once; make IDs distinct.
			c.ID = fmt.Sprintf("%s:tb:%d:%d", c.ID, *t.ID, *f.ID)
			out = append(out, c)
		}
	}
	return out, nil
}
func torboxFail(w http.ResponseWriter, e error) {
	var api torbox.APIError
	if errors.As(e, &api) && api.Status == 429 {
		w.Header().Set("Retry-After", "30")
		fail(w, 503, "TORBOX_RATE_LIMITED")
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
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	t, e := h.TorBox.Torrent(ctx, l.TorrentID)
	if e != nil {
		torboxFail(w, e)
		return
	}
	if !t.Finished || !t.Present || torbox.Hash(t.Hash) != l.Hash {
		fail(w, 409, "TORBOX_FILE_NOT_READY")
		return
	}
	matches := 0
	for _, f := range t.Files {
		if f.ID != nil && *f.ID == l.FileID && torbox.Video(f) {
			matches++
		}
	}
	if matches != 1 {
		fail(w, 404, "TORBOX_FILE_NOT_FOUND")
		return
	}
	link, e := h.TorBox.DownloadLink(ctx, l.TorrentID, l.FileID)
	if e != nil {
		torboxFail(w, e)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	// Do not use http.Redirect: it writes an HTML body containing the CDN URL.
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
	cached, e := h.TorBox.Cached(ctx, hashes)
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
