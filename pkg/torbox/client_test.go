package torbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestCacheBatching(t *testing.T) {
	key := "private-test-key"
	var calls atomic.Int32
	hashes := []string{}
	for i := 0; i < 201; i++ {
		hashes = append(hashes, fmt.Sprintf("%040x", i))
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != "GET" || r.URL.Path != "/checkcached" || r.Header.Get("Authorization") != "Bearer "+key || r.URL.Query().Get("format") != "object" || r.URL.Query().Get("list_files") != "false" {
			t.Errorf("unexpected request")
		}
		batch := strings.Split(r.URL.Query().Get("hash"), ",")
		if len(batch) > 100 {
			t.Errorf("oversized batch")
		}
		rows := map[string]CacheEntry{}
		for _, h := range batch {
			rows[h] = CacheEntry{Hash: h}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": rows})
	}))
	defer upstream.Close()
	c := Client{Key: key, Base: upstream.URL}
	out, e := c.Cached(context.Background(), append(hashes, hashes[0], strings.ToUpper(hashes[1]), "invalid"), false)
	if e != nil || calls.Load() != 3 || len(out) != 201 {
		t.Fatal(len(out), calls.Load(), e)
	}
}
func TestCacheFailureIsNotMiss(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(429) }))
	defer upstream.Close()
	c := Client{Key: "key", Base: upstream.URL}
	out, e := c.Cached(context.Background(), []string{strings.Repeat("a", 40)}, true)
	if out != nil || e == nil {
		t.Fatal(out, e)
	}
}
func TestLibraryPagination(t *testing.T) {
	calls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		offset := r.URL.Query().Get("offset")
		if r.URL.Query().Get("bypass_cache") != "" || r.URL.Query().Get("files") != "true" {
			t.Error("unexpected list query")
		}
		rows := []Torrent{}
		switch offset {
		case "0":
			rows = make([]Torrent, 1000)
		case "1000":
			rows = make([]Torrent, 1)
		default:
			t.Error(offset)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": rows})
	}))
	defer upstream.Close()
	c := Client{Key: "key", Base: upstream.URL}
	out, e := c.Library(context.Background())
	if e != nil || calls != 2 || len(out) != 1001 {
		t.Fatal(len(out), calls, e)
	}
}
func TestExactFileMatching(t *testing.T) {
	a, b, c := int64(0), int64(1), int64(2)
	files := []File{{ID: &a, Name: "season/episode1.mkv", Size: 1000}, {ID: &b, Name: "season/episode2.mkv", Size: 2000}, {ID: &c, Name: "season/sample.mkv", Size: 10}}
	if f, ok := MatchFile(files, "episode2.mkv", false); !ok || *f.ID != 1 {
		t.Fatal(f, ok)
	}
	if _, ok := MatchFile(files, "", false); ok {
		t.Fatal("guessed series file")
	}
	if _, ok := MatchFile(files, "", true); ok {
		t.Fatal("guessed movie from multiple files")
	}
	if f, ok := MatchFile(files[:1], "", true); !ok || *f.ID != 0 {
		t.Fatal(f, ok)
	}
	files = append(files, File{ID: &c, Name: "other/episode2.mkv", Size: 2000})
	if _, ok := MatchFile(files, "episode2.mkv", false); ok {
		t.Fatal("ambiguous basename accepted")
	}
	if f, ok := MatchFile(files, "season/episode2.mkv", false); !ok || *f.ID != 1 {
		t.Fatal(f, ok)
	}
}
func TestCacheLimit(t *testing.T) {
	hashes := []string{}
	for i := 0; i <= MaxCacheHashes; i++ {
		hashes = append(hashes, fmt.Sprintf("%040x", i))
	}
	c := Client{Key: "key", Base: "http://127.0.0.1:1"}
	if _, e := c.Cached(context.Background(), hashes, true); e == nil {
		t.Fatal("unbounded cache lookup")
	}
}
func TestCacheFiles(t *testing.T) {
	hash := strings.Repeat("a", 40)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("list_files") != "true" {
			t.Error("files not requested")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": map[string]any{hash: map[string]any{"hash": hash, "files": []any{map[string]any{"name": "Movie/movie.mkv", "size": 10}}}}})
	}))
	defer upstream.Close()
	c := Client{Key: "key", Base: upstream.URL}
	out, e := c.Cached(context.Background(), []string{hash}, true)
	if e != nil || len(out[hash].Files) != 1 {
		t.Fatal(out, e)
	}
	if f, ok := MatchFile(out[hash].Files, "movie.mkv", false); !ok || f.ID != nil {
		t.Fatal("cache files without IDs must still match by name", f, ok)
	}
}
func TestAddOnlyIfCached(t *testing.T) {
	hash := strings.Repeat("a", 40)
	key := "private-key"
	var cached atomic.Bool
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/createtorrent" || r.Header.Get("Authorization") != "Bearer "+key || r.URL.RawQuery != "" {
			t.Error("unexpected create request")
		}
		if r.FormValue("magnet") != "magnet:?xt=urn:btih:"+hash || r.FormValue("add_only_if_cached") != "true" || r.FormValue("allow_zip") != "false" {
			t.Error("create without cache-only guard")
		}
		if !cached.Load() {
			w.WriteHeader(404)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": false, "error": "DOWNLOAD_NOT_CACHED", "detail": "echo " + key})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": map[string]any{"torrent_id": 9, "hash": hash}})
	}))
	defer upstream.Close()
	c := Client{Key: key, Base: upstream.URL}
	_, e := c.Add(context.Background(), hash)
	var api APIError
	if !errors.As(e, &api) || api.Status != 404 || api.Code != "DOWNLOAD_NOT_CACHED" || strings.Contains(e.Error(), key) {
		t.Fatal(e)
	}
	cached.Store(true)
	if id, e := c.Add(context.Background(), strings.ToUpper(hash)); e != nil || id != 9 {
		t.Fatal(id, e)
	}
	if _, e := c.Add(context.Background(), "not-a-hash"); e == nil {
		t.Fatal("invalid hash accepted")
	}
}
func TestDownloadLinkSafety(t *testing.T) {
	// TorBox CDN links carry the account key; that is accepted for the redirect.
	for _, v := range []struct {
		link string
		ok   bool
	}{{"https://cdn.example/file?sig=valid", true}, {"https://store-1.cdn.example/dl/private-key/1/2", true}, {"https://cdn.example/file?token=private-key", true}, {"https://api.torbox.app/link", false}, {"https://user:pass@cdn.example/file", false}, {"http://cdn.example/file", false}, {"cdn.example/file", false}} {
		t.Run(v.link, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("token") != "private-key" || r.URL.Query().Get("redirect") != "false" || r.URL.Query().Get("torrent_id") != "0" || r.URL.Query().Get("file_id") != "0" {
					t.Error("incorrect download query")
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": v.link})
			}))
			defer upstream.Close()
			c := Client{Key: "private-key", Base: upstream.URL}
			link, e := c.DownloadLink(context.Background(), 0, 0)
			if (e == nil) != v.ok || (e != nil && strings.Contains(e.Error(), "private-key")) || (e == nil && link != v.link) {
				t.Fatal(link, e)
			}
		})
	}
}
func TestErrorsNeverContainKey(t *testing.T) {
	c := Client{Key: "private-key", Base: "http://127.0.0.1:1"}
	if _, e := c.DownloadLink(context.Background(), 1, 2); e == nil || strings.Contains(e.Error(), "private-key") {
		t.Fatal(e)
	}
}
