package handler

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVercelHandler(t *testing.T) {
	t.Setenv("STREAM_FEED_TOKEN", "")
	t.Setenv("STREAM_API_TOKEN", "")
	t.Setenv("STREAM_UPSTREAMS", "")
	t.Setenv("STREAM_CONFIG_JSON", "")
	w := httptest.NewRecorder()
	Handler(w, httptest.NewRequest("GET", "/api/stream?resource=manifest", nil))
	if w.Code != 503 {
		t.Fatal(w.Code)
	}
	f, a := strings.Repeat("f", 32), strings.Repeat("a", 32)
	t.Setenv("STREAM_FEED_TOKEN", f)
	t.Setenv("STREAM_API_TOKEN", a)
	for _, v := range []struct {
		path string
		want int
	}{
		{"/api/stream?resource=health", 200},
		{"/api/stream?resource=manifest", 401},
		{"/api/stream?resource=manifest&token=" + f, 200},
		{"/api/stream?resource=stream&token=" + f + "&type=movie&id=tt1234567", 503},
	} {
		w := httptest.NewRecorder()
		Handler(w, httptest.NewRequest("GET", v.path, nil))
		if w.Code != v.want {
			t.Fatal(v.path, w.Code)
		}
	}
}
