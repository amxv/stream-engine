package engine

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func fixture(t *testing.T) []Candidate {
	t.Helper()
	b, e := os.ReadFile("../../tests/fixtures.json")
	if e != nil {
		t.Fatal(e)
	}
	c, e := ParseCandidates(b)
	if e != nil {
		t.Fatal(e)
	}
	return c
}
func ids(r Result) []string {
	a := []string{}
	for _, s := range r.Results {
		a = append(a, s.ID)
	}
	return a
}
func candidate(id, tag string, seeds int64) Candidate {
	return Candidate{ID: id, Title: "Example", Filename: "Example.2024." + tag, Seeders: ptr(seeds), Availability: "p2p"}
}
func TestRanking(t *testing.T) {
	cs := fixture(t)
	cfg := Defaults()
	r := Rank(cs, cfg)
	if !reflect.DeepEqual(ids(r), []string{"A", "B", "D", "C"}) || !reflect.DeepEqual(r.Reasons, []string{"IMAX_TIEBREAK"}) || len(r.Excluded) != 2 {
		t.Fatalf("%+v", r)
	}
	slices.Reverse(cs)
	if !reflect.DeepEqual(r, Rank(cs, cfg)) {
		t.Fatal("permutation changes result")
	}
	cfg.Ranking.MaxResults = 1
	if got := Rank(cs, cfg); val(got.SelectedID, "") != "A" {
		t.Fatal(got)
	}
}
func TestLabels(t *testing.T) {
	for _, v := range []struct {
		tag  string
		want []string
	}{
		{"2160p.HDR10+", []string{"4K", "HDR10+"}},
		{"2160p.HDR10", []string{"4K", "HDR10"}},
		{"2160p.HDR", []string{"4K", "HDR"}},
		{"1080p.HDRip.10bit", []string{"1080p"}},
		{"480p.DVDRip", []string{"480p"}},
		{"2160p.Dolby.Vision.HDR10", []string{"4K", "DV", "HDR10"}},
		{"1080p.English.Audio", []string{"1080p"}},
		{"1080p.Eng.Subs", []string{"1080p", "Eng subs?"}},
	} {
		t.Run(v.tag, func(t *testing.T) {
			if got := Labels(Normalize(candidate("x", v.tag, 1))); !reflect.DeepEqual(got, v.want) {
				t.Fatalf("%v != %v", got, v.want)
			}
		})
	}
	c := Candidate{ID: "x", Title: "IMAX DV", Filename: "IMAX.DV.2024.1080p.WEB-DL"}
	if got := Labels(Normalize(c)); !reflect.DeepEqual(got, []string{"1080p"}) {
		t.Fatal(got)
	}
}
func TestSubtitleEvidence(t *testing.T) {
	c := candidate("a", "1080p.Eng.Subs", 1)
	cfg := Defaults()
	cfg.Filter.RequireEnglishSubtitles = true
	if len(Rank([]Candidate{c}, cfg).Results) != 0 {
		t.Fatal("unverified accepted")
	}
	c.SubtitleTracks = []string{"en-US"}
	if !slices.Contains(Labels(Normalize(c)), "Eng subs") {
		t.Fatal("missing label")
	}
	c.SubtitleTracks = []string{"fr"}
	c.SubtitleTracksComplete = true
	if Normalize(c).EnglishSubtitles != "no" {
		t.Fatal("track list did not override")
	}
}
func TestQualityAndCompatibility(t *testing.T) {
	cfg := Defaults()
	if r := Rank([]Candidate{candidate("a", "1080p.IMAX", 999), candidate("b", "2160p", 1)}, cfg); val(r.SelectedID, "") != "b" {
		t.Fatal(r)
	}
	cfg.Device.SupportsDV = false
	if r := Rank([]Candidate{candidate("a", "2160p.DV", 1), candidate("b", "2160p.DV.HDR10", 1)}, cfg); !reflect.DeepEqual(ids(r), []string{"b"}) {
		t.Fatal(r)
	}
	cfg.Device.SupportsHDR10 = false
	if r := Rank([]Candidate{candidate("a", "2160p.HDR", 1)}, cfg); len(r.Results) != 0 {
		t.Fatal(r)
	}
}
func TestAvailabilityAndDedupe(t *testing.T) {
	a := candidate("a", "2160p", 0)
	a.Availability = "ready"
	b := candidate("b", "2160p", 0)
	b.Availability = "unknown"
	b.Seeders = nil
	if r := Rank([]Candidate{a, b}, Defaults()); val(r.SelectedID, "") != "a" {
		t.Fatal(r)
	}
	a = candidate("a", "1080p", 2)
	b = candidate("b", "1080p", 1)
	c := candidate("c", "1080p", 1)
	a.Playback = map[string]any{"infoHash": "abc", "fileIdx": 1}
	b.Playback = a.Playback
	c.Playback = map[string]any{"infoHash": "abc", "fileIdx": 2}
	if r := Rank([]Candidate{a, b, c}, Defaults()); !reflect.DeepEqual(ids(r), []string{"a", "c"}) {
		t.Fatal(r)
	}
}
func TestPlaybackPreservation(t *testing.T) {
	c := candidate("a", "2160p", 3)
	c.Playback = map[string]any{"url": "https://example.test/secret", "behaviorHints": map[string]any{"proxyHeaders": map[string]any{"Authorization": "secret"}}, "subtitles": []any{map[string]any{"lang": "en"}}}
	s := Normalize(c)
	f := Format(s, true)
	if f["url"] != c.Playback["url"] || !reflect.DeepEqual(f["subtitles"], c.Playback["subtitles"]) || !reflect.DeepEqual(f["behaviorHints"].(map[string]any)["proxyHeaders"], c.Playback["behaviorHints"].(map[string]any)["proxyHeaders"]) {
		t.Fatal(f)
	}
	if _, ok := c.Playback["name"]; ok {
		t.Fatal("mutated input")
	}
	b, _ := json.Marshal(Explain(Rank([]Candidate{c}, Defaults())))
	if strings.Contains(string(b), "secret") {
		t.Fatal("secret leaked")
	}
}
func TestSchema(t *testing.T) {
	for _, raw := range []string{`{"unknown":true}`, `{"ranking":{"maxResults":0}}`, `{"ranking":{"mode":"best-then-seeders"}}`, `{"version":2}`} {
		if _, e := ParseConfig([]byte(raw)); e == nil {
			t.Fatal(raw)
		}
	}
	for _, raw := range []string{`null`, `{}`, `[{"id":"x"},{"id":"x"}]`, `[{"id":"x","seeders":-1}]`} {
		if _, e := ParseCandidates([]byte(raw)); e == nil {
			t.Fatal(raw)
		}
	}
	c, e := ParseCandidate([]byte(`{"id":"a","filename":"Example.2024.2160p","resolution":null}`))
	if e != nil || Normalize(c).Resolution != nil {
		t.Fatal(c, e)
	}
	if r := Rank(nil, Defaults()); r.SelectedID != nil || r.Results == nil {
		t.Fatal(r)
	}
}

func TestFormatTitles(t *testing.T) {
	r := 1080
	size := int64(1_400_000_000)
	seeds := int64(866)
	name := "Show S01E01.mp4"
	for _, v := range []struct {
		s    Stream
		best bool
		want string
	}{
		{Stream{Resolution: &r, DynamicRange: []string{"dv", "hdr10"}, DebridProvider: "torbox"}, true, "Best · 1080p · DV · HDR10"},
		{Stream{Resolution: &r, DebridProvider: "torbox"}, false, "1080p"},
		{Stream{DebridProvider: "torbox", SizeBytes: &size, Seeders: &seeds, Filename: &name}, false, "Unknown quality"},
		{Stream{DebridProvider: "torbox"}, true, "Best · Unknown quality"},
	} {
		got := Format(v.s, v.best)
		if got["name"] != v.want {
			t.Errorf("name %q, want %q", got["name"], v.want)
		}
		for _, f := range []string{"name", "description"} {
			if strings.Contains(got[f].(string), "TB") {
				t.Errorf("%s shows provider tag: %q", f, got[f])
			}
		}
	}
}
