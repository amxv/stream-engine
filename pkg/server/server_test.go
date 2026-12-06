package server

import (
	"encoding/json"
	"github.com/amxv/stream-engine/pkg/engine"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdapterAndRoutes(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/stream/movie/tt1234567.json" {
			t.Errorf("unexpected upstream path %s", r.URL.Path)
		}
		w.Write([]byte(`{"streams":[{"infoHash":"a","fileIdx":0,"description":"Example.2024.IMAX.2160p.WEB-DL.DV.HDR10\n👤 40"},{"infoHash":"b","fileIdx":0,"description":"Example.2024.2160p.WEB-DL.DV.HDR10\n👤 900"},{"infoHash":"c","fileIdx":0,"description":"Example.2024.1080p.WEB-DL\n👤 1700","subtitles":[{"lang":"en"}]}]}`))
	}))
	defer upstream.Close()
	h := &Handler{Config: engine.Defaults(), Upstreams: []string{upstream.URL}, Private: true, FeedToken: strings.Repeat("f", 32), APIToken: strings.Repeat("a", 32)}
	token := h.FeedToken
	for _, path := range []string{"/stremio/" + token + "/stream/movie/tt1234567.json", "/api/stream?resource=stream&type=movie&id=tt1234567&token=" + token} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
		var body struct {
			Streams []map[string]any `json:"streams"`
		}
		if e := json.Unmarshal(w.Body.Bytes(), &body); e != nil {
			t.Fatal(e)
		}
		if len(body.Streams) != 3 || body.Streams[0]["infoHash"] != "a" || body.Streams[1]["infoHash"] != "b" || body.Streams[2]["infoHash"] != "c" {
			t.Fatal(body)
		}
		if body.Streams[0]["name"] != "Best · 4K · IMAX · DV · HDR10" {
			t.Fatal(body.Streams[0])
		}
		if strings.Contains(body.Streams[2]["description"].(string), "Eng subs") {
			t.Fatal("external subs inferred as embedded")
		}
	}
	for _, path := range []string{"/manifest.json", "/stremio/wrong/manifest.json", "/api/stream?resource=manifest", "/v1/schema"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 401 {
			t.Fatalf("%s: %d", path, w.Code)
		}
	}
	for _, path := range []string{"/stremio/" + token + "/manifest.json", "/api/stream?resource=manifest&token=" + token} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatal(path, w.Code)
		}
	}
	for _, v := range []struct {
		auth string
		want int
	}{{h.APIToken, 401}, {"Bearer " + h.APIToken, 200}} {
		r := httptest.NewRequest("POST", "/v1/explain", strings.NewReader(`[{"id":"a","resolution":2160,"availability":"ready"}]`))
		r.Header.Set("Authorization", v.auth)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != v.want {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}
func TestUpstreamFailures(t *testing.T) {
	h := &Handler{Config: engine.Defaults()}
	req := httptest.NewRequest("GET", "/stream/movie/tt1234567.json", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 503 {
		t.Fatal(w.Code)
	}
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }))
	defer bad.Close()
	h.Upstreams = []string{bad.URL}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 502 {
		t.Fatal(w.Code)
	}
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"streams":[]}`)) }))
	defer good.Close()
	h.Upstreams = append(h.Upstreams, good.URL)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"streams":[]`) {
		t.Fatal(w.Code, w.Body.String())
	}
}
func TestPrivateConfiguration(t *testing.T) {
	t.Setenv("STREAM_FEED_TOKEN", "")
	t.Setenv("STREAM_API_TOKEN", "")
	if _, e := FromEnv(true); e == nil {
		t.Fatal("missing token accepted")
	}
	t.Setenv("STREAM_FEED_TOKEN", strings.Repeat("f", 32))
	t.Setenv("STREAM_API_TOKEN", strings.Repeat("a", 32))
	t.Setenv("STREAM_UPSTREAMS", "http://example.test")
	if _, e := FromEnv(true); e == nil {
		t.Fatal("insecure upstream accepted")
	}
	t.Setenv("STREAM_UPSTREAMS", "https://example.test/manifest.json")
	h, e := FromEnv(true)
	if e != nil || h.Upstreams[0] != "https://example.test" {
		t.Fatal(h, e)
	}
}
