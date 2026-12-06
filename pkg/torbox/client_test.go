package torbox

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCacheBatching(t *testing.T) {
	key := "private-test-key"
	calls := 0
	hashes := []string{}
	for i := 0; i < 201; i++ {
		hashes = append(hashes, fmt.Sprintf("%040x", i))
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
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
	out, e := c.Cached(context.Background(), append(hashes, hashes[0], strings.ToUpper(hashes[1]), "invalid"))
	if e != nil || calls != 3 || len(out) != 201 {
		t.Fatal(len(out), calls, e)
	}
}
func TestCacheFailureIsNotMiss(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(429) }))
	defer upstream.Close()
	c := Client{Key: "key", Base: upstream.URL}
	out, e := c.Cached(context.Background(), []string{strings.Repeat("a", 40)})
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
func TestDownloadLinkSafety(t *testing.T) {
	for _, v := range []struct {
		link string
		ok   bool
	}{{"https://cdn.example/file?sig=valid", true}, {"https://api.torbox.app/link", false}, {"https://cdn.example/file?token=private-key", false}, {"http://cdn.example/file", false}} {
		t.Run(v.link, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("token") != "private-key" || r.URL.Query().Get("redirect") != "false" || r.URL.Query().Get("torrent_id") != "0" || r.URL.Query().Get("file_id") != "0" {
					t.Error("incorrect download query")
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": v.link})
			}))
			defer upstream.Close()
			c := Client{Key: "private-key", Base: upstream.URL}
			_, e := c.DownloadLink(context.Background(), 0, 0)
			if (e == nil) != v.ok {
				t.Fatal(e)
			}
		})
	}
}
