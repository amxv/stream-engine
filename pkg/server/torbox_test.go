package server

import (
	"encoding/json"
	"github.com/amxv/stream-engine/pkg/engine"
	"github.com/amxv/stream-engine/pkg/torbox"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestTorBoxStreamAndPlayback(t *testing.T) {
	hashA := strings.Repeat("a", 40)
	hashB := strings.Repeat("b", 40)
	hashC := strings.Repeat("c", 40)
	hashD := strings.Repeat("d", 40)
	filenameA := "Example.2024.IMAX.2160p.WEB-DL.DV.HDR10.mkv"
	filenameB := "Example.2024.1080p.WEB-DL.mkv"
	filenameC := "Example.2024.2160p.REMUX.mkv"
	filenameD := "Example.2024.2160p.WEB-DL.DV.HDR10.mkv"
	const secret = "torbox-fixture-secret"
	var lists, lookups, links atomic.Int32
	var notPresent atomic.Bool
	torrent := func(id int, hash, name string, ready bool, fileID int) map[string]any {
		return map[string]any{"id": id, "hash": hash, "download_finished": true, "download_present": ready, "files": []any{map[string]any{"id": fileID, "name": name, "size": 1234567890}}}
	}
	a := torrent(11, hashA, filenameA, true, 41)
	b := torrent(22, hashB, filenameB, true, 72)
	c := torrent(33, hashC, filenameC, false, 99)
	d := torrent(44, hashD, filenameD, true, 13)
	tb := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error("account mutation attempted")
		}
		var data any
		switch r.URL.Path {
		case "/mylist":
			if r.Header.Get("Authorization") != "Bearer "+secret {
				t.Error("auth missing")
			}
			if r.URL.Query().Get("id") != "" {
				lookups.Add(1)
				if r.URL.Query().Get("id") != "11" || r.URL.Query().Get("bypass_cache") != "true" {
					t.Error("wrong torrent lookup")
				}
				data = torrent(11, hashA, filenameA, !notPresent.Load(), 41)
			} else {
				lists.Add(1)
				data = []any{a, b, c, d}
			}
		case "/requestdl":
			links.Add(1)
			if r.URL.Query().Get("token") != secret || r.URL.Query().Get("torrent_id") != "11" || r.URL.Query().Get("file_id") != "41" {
				t.Error("wrong file ID or auth")
			}
			data = "https://cdn.example/fixture?signature=abc"
		default:
			t.Error("unexpected TorBox endpoint")
			w.WriteHeader(404)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": data})
	}))
	defer tb.Close()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		stream := func(hash, name, seed string) map[string]any {
			return map[string]any{"infoHash": hash, "fileIdx": 0, "description": name + "\n👤 " + seed, "behaviorHints": map[string]any{"filename": name, "proxyHeaders": map[string]any{"Authorization": "upstream-secret"}}}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"streams": []any{stream(hashA, filenameA, "0"), stream(hashB, filenameB, "1700"), stream(hashC, filenameC, "9999"), stream(hashD, filenameD, "900"), stream(strings.Repeat("e", 40), filenameC, "99999")}})
	}))
	defer upstream.Close()
	h := &Handler{Config: engine.Defaults(), Upstreams: []string{upstream.URL}, Private: true, FeedToken: strings.Repeat("f", 32), APIToken: strings.Repeat("a", 32), PublicBase: "https://addon.example", TorBox: &torbox.Client{Key: secret, Base: tb.URL}}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/stremio/"+h.FeedToken+"/stream/movie/tt1234567.json", nil))
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var body struct {
		Streams []map[string]any `json:"streams"`
	}
	if e := json.Unmarshal(w.Body.Bytes(), &body); e != nil {
		t.Fatal(e)
	}
	if len(body.Streams) != 3 || body.Streams[0]["name"] != "Best · TB · 4K · IMAX · DV · HDR10" || body.Streams[1]["name"] != "TB · 1080p" || body.Streams[2]["name"] != "TB · 4K · DV · HDR10" {
		t.Fatal(body)
	}
	if lists.Load() != 1 || lookups.Load() != 0 || links.Load() != 0 {
		t.Fatal("eager playback resolution")
	}
	if strings.Contains(w.Body.String(), secret) || strings.Contains(w.Body.String(), "upstream-secret") || strings.Contains(w.Body.String(), "\"infoHash\"") {
		t.Fatal("raw credentials or P2P leaked")
	}
	link := body.Streams[0]["url"].(string)
	u, e := url.Parse(link)
	if e != nil {
		t.Fatal(e)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", u.Path, nil))
	if w.Code != 307 || w.Header().Get("Location") != "https://cdn.example/fixture?signature=abc" || links.Load() != 1 || lookups.Load() != 1 {
		t.Fatal(w.Code, w.Body.String(), links.Load(), lookups.Load())
	}
	if strings.Contains(w.Header().Get("Location"), secret) || w.Body.Len() != 0 {
		t.Fatal("unexpected redirect content")
	}
	// The same route is usable through Vercel rewrite; each playback requests fresh CDN link.
	ticket := strings.TrimPrefix(u.Path, "/torbox/play/")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/stream?resource=torbox-play&ticket="+url.QueryEscape(ticket), nil))
	if w.Code != 307 || links.Load() != 2 {
		t.Fatal(w.Code, links.Load())
	}
	// Forged ticket, expired ticket, and stale library entry all fail closed.
	for _, bad := range []string{"x." + strings.Repeat("a", 43), h.ticket(locator{TorrentID: 11, FileID: 41, Hash: hashA, Expires: time.Now().Add(-time.Minute).Unix()})} {
		w = httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/torbox/play/"+bad, nil))
		if w.Code != 401 {
			t.Fatal(w.Code)
		}
	}
	notPresent.Store(true)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", u.Path, nil))
	if w.Code != 409 || links.Load() != 2 {
		t.Fatal(w.Code, links.Load())
	}
}
func TestTorBoxCacheEndpoint(t *testing.T) {
	hashA := strings.Repeat("a", 40)
	hashB := strings.Repeat("b", 40)
	var rateLimited atomic.Bool
	tb := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rateLimited.Load() {
			w.WriteHeader(429)
			return
		}
		if r.URL.Path != "/checkcached" || r.URL.Query().Get("hash") != hashA+","+hashB {
			t.Error("unexpected cache request")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": map[string]any{hashA: map[string]any{"hash": hashA}}})
	}))
	defer tb.Close()
	h := &Handler{Config: engine.Defaults(), Private: true, APIToken: strings.Repeat("a", 32), TorBox: &torbox.Client{Key: "key", Base: tb.URL}}
	request := func(auth string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/api/stream?resource=torbox-cache", strings.NewReader(`{"hashes":["`+hashA+`","`+hashB+`"]}`))
		r.Header.Set("Authorization", auth)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := request(""); w.Code != 401 {
		t.Fatal(w.Code)
	}
	if w := request("Bearer " + h.APIToken); w.Code != 200 || !strings.Contains(w.Body.String(), "\"cached\":true") || !strings.Contains(w.Body.String(), "\"cached\":false") || !strings.Contains(w.Body.String(), "\"playabilityConfirmed\":false") {
		t.Fatal(w.Code, w.Body.String())
	}
	rateLimited.Store(true)
	if w := request("Bearer " + h.APIToken); w.Code != 503 || w.Header().Get("Retry-After") == "" || strings.Contains(w.Body.String(), "\"cached\":false") {
		t.Fatal(w.Code, w.Body.String())
	}
}

func TestTorBoxEnvironment(t *testing.T) {
	t.Setenv("STREAM_FEED_TOKEN", strings.Repeat("f", 32))
	t.Setenv("STREAM_API_TOKEN", strings.Repeat("a", 32))
	t.Setenv("STREAM_UPSTREAMS", "")
	t.Setenv("STREAM_CONFIG_JSON", "")
	t.Setenv("TORBOX_API_KEY", "test-secret")
	t.Setenv("STREAM_PUBLIC_BASE_URL", "")
	if _, err := FromEnv(true); err == nil {
		t.Fatal("missing origin accepted")
	}
	t.Setenv("STREAM_PUBLIC_BASE_URL", "http://127.0.0.1:8787")
	if _, err := FromEnv(true); err == nil {
		t.Fatal("production HTTP accepted")
	}
	if h, err := FromEnv(false); err != nil || h.TorBox == nil {
		t.Fatal(err)
	}
	t.Setenv("STREAM_PUBLIC_BASE_URL", "https://addon.example")
	if h, err := FromEnv(true); err != nil || h.TorBox == nil || h.PublicBase != "https://addon.example" {
		t.Fatal(err)
	}
	t.Setenv("STREAM_API_TOKEN", "")
	if _, err := FromEnv(false); err == nil {
		t.Fatal("missing signing token accepted")
	}
}
