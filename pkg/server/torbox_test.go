package server

import (
	"encoding/json"
	"fmt"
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

// torboxFixture is a mock TorBox API. Shared cache: A, B, D and an ambiguous
// E. C is uncached. The account library holds B and a stale (deleted) entry
// for D; A and D are added on playback.
type torboxFixture struct {
	t                                   *testing.T
	secret                              string
	files                               map[string][]any
	cached, library                     map[string]int
	checks, lists, lookups, adds, links atomic.Int32
	notPresent, notCached               atomic.Bool
	accountFiles                        atomic.Value
}

func (f *torboxFixture) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	t := f.t
	var data any
	switch r.URL.Path {
	case "/checkcached":
		f.checks.Add(1)
		if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer "+f.secret || r.URL.Query().Get("list_files") != "true" {
			t.Error("unexpected cache request")
		}
		rows := map[string]any{}
		for _, hash := range strings.Split(r.URL.Query().Get("hash"), ",") {
			if _, ok := f.cached[hash]; ok {
				rows[hash] = map[string]any{"hash": hash, "name": "Cached " + hash[:4], "files": f.files[hash]}
			}
		}
		data = rows
	case "/mylist":
		if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer "+f.secret {
			t.Error("unexpected list request")
		}
		id := r.URL.Query().Get("id")
		if id == "" {
			f.lists.Add(1)
			rows := []any{}
			for hash, id := range f.library {
				rows = append(rows, map[string]any{"id": id, "hash": hash, "download_finished": true, "download_present": true, "files": f.files[hash]})
			}
			data = rows
			break
		}
		f.lookups.Add(1)
		if r.URL.Query().Get("bypass_cache") != "true" {
			t.Error("stale playback lookup")
		}
		for hash, n := range f.cached {
			if id == fmt.Sprint(n) {
				files := f.files[hash]
				if override, ok := f.accountFiles.Load().([]any); ok && override != nil {
					files = override
				}
				data = map[string]any{"id": n, "hash": hash, "download_finished": true, "download_present": !f.notPresent.Load(), "files": files}
			}
		}
	case "/createtorrent":
		f.adds.Add(1)
		if r.Method != "POST" || r.Header.Get("Authorization") != "Bearer "+f.secret || r.FormValue("add_only_if_cached") != "true" || r.FormValue("allow_zip") != "false" {
			t.Error("unsafe torrent creation")
		}
		hash := strings.TrimPrefix(r.FormValue("magnet"), "magnet:?xt=urn:btih:")
		id, ok := f.cached[hash]
		if !ok || f.notCached.Load() {
			w.WriteHeader(404)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": false, "error": "DOWNLOAD_NOT_CACHED", "detail": "token " + f.secret, "data": nil})
			return
		}
		data = map[string]any{"torrent_id": id, "hash": hash}
	case "/requestdl":
		f.links.Add(1)
		if r.URL.Query().Get("token") != f.secret || r.URL.Query().Get("redirect") != "false" {
			t.Error("wrong download auth")
		}
		// Real TorBox CDN links embed the account key.
		data = "https://cdn.example/dl/" + f.secret + "/" + r.URL.Query().Get("torrent_id") + "/" + r.URL.Query().Get("file_id")
	default:
		t.Error("unexpected TorBox endpoint", r.URL.Path)
		w.WriteHeader(404)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": data})
}

func TestTorBoxStreamAndPlayback(t *testing.T) {
	hashA, hashB, hashC, hashD, hashE := strings.Repeat("a", 40), strings.Repeat("b", 40), strings.Repeat("c", 40), strings.Repeat("d", 40), strings.Repeat("e", 40)
	filenameA := "Example.2024.IMAX.2160p.WEB-DL.DV.HDR10.mkv"
	filenameB := "Example.2024.1080p.WEB-DL.mkv"
	filenameC := "Example.2024.2160p.REMUX.mkv"
	filenameD := "Example.2024.2160p.WEB-DL.DV.HDR10.mkv"
	file := func(id int, name string, size int) map[string]any {
		return map[string]any{"id": id, "name": name, "short_name": name[strings.LastIndex(name, "/")+1:], "size": size}
	}
	const secret = "torbox-fixture-secret"
	tb := &torboxFixture{t: t, secret: secret,
		cached:  map[string]int{hashA: 11, hashB: 22, hashD: 44, hashE: 55},
		library: map[string]int{hashB: 22, hashD: 43},
		files: map[string][]any{
			hashA: {file(40, "Example A/Sample/sample.mkv", 1000), file(41, "Example A/"+filenameA, 1234567890), file(42, "Example A/readme.txt", 10)},
			hashB: {file(72, "Example B/"+filenameB, 1234567890)},
			hashD: {file(13, "Example D/"+filenameD, 1234567890)},
			hashE: {file(1, "One/"+filenameC, 1234567890), file(2, "Two/"+filenameC, 1234567890)},
		}}
	server := httptest.NewServer(tb)
	defer server.Close()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		stream := func(hash, name, seed string) map[string]any {
			return map[string]any{"infoHash": hash, "fileIdx": 0, "description": name + "\n👤 " + seed, "behaviorHints": map[string]any{"filename": name, "bingeGroup": "upstream|" + hash[:1], "proxyHeaders": map[string]any{"Authorization": "upstream-secret"}}}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"streams": []any{stream(hashA, filenameA, "0"), stream(hashB, filenameB, "1700"), stream(hashC, filenameC, "9999"), stream(hashD, filenameD, "900"), stream(hashE, filenameC, "99999")}})
	}))
	defer upstream.Close()
	h := &Handler{Config: engine.Defaults(), Upstreams: []string{upstream.URL}, Private: true, FeedToken: strings.Repeat("f", 32), APIToken: strings.Repeat("a", 32), PublicBase: "https://addon.example", TorBox: &torbox.Client{Key: secret, Base: server.URL}}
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
	// Uncached C and ambiguous E are dropped; ranking is ours: quality tier
	// first (IMAX leads its tier), and seeds only order streams within a tier.
	if len(body.Streams) != 3 || body.Streams[0]["name"] != "Best · 4K · IMAX · DV · HDR10" || body.Streams[1]["name"] != "4K · DV · HDR10" || body.Streams[2]["name"] != "1080p" {
		t.Fatal(body)
	}
	hints := body.Streams[0]["behaviorHints"].(map[string]any)
	if hints["filename"] != filenameA || hints["bingeGroup"] != "upstream|a" || hints["videoSize"] != float64(1234567890) || hints["proxyHeaders"] != nil {
		t.Fatal(hints)
	}
	if tb.checks.Load() != 1 || tb.lists.Load() != 0 || tb.lookups.Load() != 0 || tb.adds.Load() != 0 || tb.links.Load() != 0 {
		t.Fatal("eager playback resolution or account mutation during listing")
	}
	if strings.Contains(w.Body.String(), secret) || strings.Contains(w.Body.String(), "upstream-secret") || strings.Contains(w.Body.String(), "\"infoHash\"") {
		t.Fatal("raw credentials or P2P leaked")
	}
	path := func(i int) string {
		u, e := url.Parse(body.Streams[i]["url"].(string))
		if e != nil || u.Host != "addon.example" {
			t.Fatal(e, u)
		}
		return u.Path
	}
	play := func(target string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", target, nil))
		return w
	}
	// A is cached but not in the account: add it, re-verify, then redirect.
	w = play(path(0))
	if w.Code != 307 || w.Header().Get("Location") != "https://cdn.example/dl/"+secret+"/11/41" || w.Body.Len() != 0 || tb.adds.Load() != 1 || tb.lookups.Load() != 1 || tb.links.Load() != 1 {
		t.Fatal(w.Code, w.Body.String(), tb.adds.Load(), tb.lookups.Load(), tb.links.Load())
	}
	if w.Header().Get("Cache-Control") != "private, no-store" || w.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Fatal(w.Header())
	}
	// B is already in the account library: no add.
	w = play(path(2))
	if w.Code != 307 || w.Header().Get("Location") != "https://cdn.example/dl/"+secret+"/22/72" || tb.adds.Load() != 1 {
		t.Fatal(w.Code, tb.adds.Load())
	}
	// A stale library entry (D) is re-verified; the deleted torrent is re-added.
	w = play(path(1))
	if w.Code != 307 || w.Header().Get("Location") != "https://cdn.example/dl/"+secret+"/44/13" || tb.adds.Load() != 2 {
		t.Fatal(w.Code, tb.adds.Load())
	}
	// The same route works through the Vercel rewrite; each play requests a fresh link.
	ticket := strings.TrimPrefix(path(0), "/torbox/play/")
	w = play("/api/stream?resource=torbox-play&ticket=" + url.QueryEscape(ticket))
	if w.Code != 307 || tb.links.Load() != 4 {
		t.Fatal(w.Code, tb.links.Load())
	}
	// Forged and expired tickets fail closed before any TorBox request.
	before := tb.lists.Load()
	for _, bad := range []string{"x." + strings.Repeat("a", 43), h.ticket(locator{Hash: hashA, Name: "Example A/" + filenameA, Expires: time.Now().Add(-time.Minute).Unix()}), h.ticket(locator{Hash: hashA, Expires: time.Now().Add(time.Hour).Unix()})} {
		if w := play("/torbox/play/" + bad); w.Code != 401 {
			t.Fatal(w.Code)
		}
	}
	if tb.lists.Load() != before {
		t.Fatal("unverified ticket reached TorBox")
	}
	// An ambiguous account file never gets a link.
	tb.accountFiles.Store([]any{file(1, "One/"+filenameA, 5), file(2, "Two/"+filenameA, 5)})
	if w := play(path(0)); w.Code != 404 || tb.links.Load() != 4 {
		t.Fatal(w.Code, tb.links.Load())
	}
	tb.accountFiles.Store([]any(nil))
	// Not present in the account: no link.
	tb.notPresent.Store(true)
	if w := play(path(0)); w.Code != 409 || tb.links.Load() != 4 {
		t.Fatal(w.Code, tb.links.Load())
	}
	tb.notPresent.Store(false)
	// Evicted from TorBox's cache since listing: refuse, never start a download.
	tb.notCached.Store(true)
	if w := play(path(0)); w.Code != 409 || !strings.Contains(w.Body.String(), "TORBOX_NOT_CACHED") || strings.Contains(w.Body.String(), secret) || tb.links.Load() != 4 {
		t.Fatal(w.Code, w.Body.String())
	}
}

func TestTorBoxSeriesRequiresExactFile(t *testing.T) {
	hash := strings.Repeat("a", 40)
	pack := func(name string) map[string]any { return map[string]any{"name": "Show.S01/" + name, "size": 1000} }
	tb := &torboxFixture{t: t, secret: "key", cached: map[string]int{hash: 7},
		files: map[string][]any{hash: {pack("Show.S01E01.1080p.WEB-DL.mkv"), pack("Show.S01E02.1080p.WEB-DL.mkv")}}}
	server := httptest.NewServer(tb)
	defer server.Close()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"streams": []any{
			map[string]any{"infoHash": hash, "fileIdx": 1, "behaviorHints": map[string]any{"filename": "Show.S01E02.1080p.WEB-DL.mkv"}},
			map[string]any{"infoHash": hash, "fileIdx": 0, "title": "no filename"},
		}})
	}))
	defer upstream.Close()
	h := &Handler{Config: engine.Defaults(), Upstreams: []string{upstream.URL}, APIToken: strings.Repeat("a", 32), PublicBase: "http://127.0.0.1:8787", TorBox: &torbox.Client{Key: "key", Base: server.URL}}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/stream/series/tt1234567:1:2.json", nil))
	var body struct {
		Streams []map[string]any `json:"streams"`
	}
	if e := json.Unmarshal(w.Body.Bytes(), &body); e != nil || len(body.Streams) != 1 {
		t.Fatal(w.Body.String())
	}
	if hints := body.Streams[0]["behaviorHints"].(map[string]any); hints["filename"] != "Show.S01E02.1080p.WEB-DL.mkv" {
		t.Fatal(hints)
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
		if r.URL.Path != "/checkcached" || r.URL.Query().Get("hash") != hashA+","+hashB || r.URL.Query().Get("list_files") != "false" {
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
