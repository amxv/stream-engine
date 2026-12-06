package engine

import (
	"reflect"
	"testing"
)

// release builds a candidate the way the HTTP adapter does: no title, so the
// parser reads tags after the first year or resolution marker.
func release(id, filename string, seeds int64, availability string) Candidate {
	return Candidate{ID: id, Filename: filename, Seeders: ptr(seeds), Availability: availability}
}

// The production list for Severance S01E01 before tier ranking, as TorBox
// returned it (cached, so ready).
func TestSeveranceScreenshotOrder(t *testing.T) {
	cs := []Candidate{
		release("4k-dv", "Severance S01E01 Good News About Hell 2160p ATVP WEB-DL DDP5 1 Atmos DV HDR10 H 265-CRFW.mkv", 2, "ready"),
		release("unknown", "Severance S01E01.mp4", 866, "ready"),
		release("1080-webrip-x265", "Severance.S01E01.1080p.WEBRip.x265-RARBG[eztv.re].mp4", 529, "ready"),
		release("1080-bluray-x265", "Severance (2022) - S01E01 - Good News About Hell (1080p BluRay x265 Silence).mkv", 398, "ready"),
		release("720-webrip-x264", "Severance.S01E01.720p.ATVP.WEBRip.x264-GalaxyTV.mkv", 272, "ready"),
		release("1080-web-h265", "Severance.S01E01.MULTi.1080p.WEB.H265-FW.mkv", 213, "ready"),
	}
	r := Rank(cs, Defaults())
	want := []string{"4k-dv", "1080-bluray-x265", "1080-web-h265", "1080-webrip-x265", "720-webrip-x264", "unknown"}
	if got := ids(r); !reflect.DeepEqual(got, want) {
		t.Fatalf("order %v, want %v", got, want)
	}
	if got := Streams(r)[0]["name"]; got != "Best · 4K · DV · HDR10" {
		t.Fatalf("best %q", got)
	}
	if !reflect.DeepEqual(r.Reasons, []string{"BEST_RESOLUTION"}) {
		t.Fatal(r.Reasons)
	}
}

// Every tier, each with fewer seeds than the tier below it: seeds never lift a
// stream over a better tier. HDR10+ counts as HDR10; unknown resolution is last.
func TestQualityTiers(t *testing.T) {
	tags := []struct{ id, tag string }{
		{"4k-dv-hdr10", "2160p.WEB-DL.DV.HDR10.x265"},
		{"4k-dv-hdr", "2160p.WEB-DL.DV.HDR.x265"},
		{"4k-dv", "2160p.WEB-DL.DV.x265"},
		{"4k-hdr10plus", "2160p.WEB-DL.HDR10+.x265"},
		{"4k-hdr10", "2160p.WEB-DL.HDR10.x265"},
		{"4k-hdr", "2160p.WEB-DL.HDR.x265"},
		{"4k", "2160p.WEB-DL.x265"},
		{"1080p-hdr", "1080p.WEB-DL.DV.HDR10.x265"},
		{"1080p", "1080p.WEB-DL.x265"},
		{"720p", "720p.WEB-DL.x265"},
		{"480p", "480p.WEB-DL.x265"},
		{"unknown", "WEB-DL.x265"},
	}
	cs := []Candidate{}
	want := []string{}
	for i, v := range tags {
		seeds := int64(10 * (i + 1))
		if v.id == "4k-hdr10plus" {
			seeds = 1000 // ties with HDR10 tier, so seeds decide
		}
		if v.id == "1080p-hdr" {
			seeds = 1 // HDR does not split tiers below 4K
		}
		cs = append(cs, candidate(v.id, v.tag, seeds))
		want = append(want, v.id)
	}
	want[3], want[4] = "4k-hdr10plus", "4k-hdr10"
	want[7], want[8] = "1080p", "1080p-hdr"
	if got := ids(Rank(cs, Defaults())); !reflect.DeepEqual(got, want) {
		t.Fatalf("order %v\nwant  %v", got, want)
	}
}

// Within a tier: IMAX, then source (remux > BluRay/BDRip > WEB-DL > other),
// then codec (HEVC > AVC > other), then seeds.
func TestWithinTierOrder(t *testing.T) {
	cs := []Candidate{
		candidate("other-unknown-codec", "1080p.WEBRip", 9000),
		candidate("other-x264", "1080p.HDTV.x264", 5000),
		candidate("other-x265", "1080p.WEBRip.x265", 50),
		candidate("webdl-x264", "1080p.WEB-DL.x264", 4000),
		candidate("webdl-hevc", "1080p.WEB-DL.HEVC", 40),
		candidate("bluray-x264", "1080p.BluRay.x264", 3000),
		candidate("bdrip-x265", "1080p.BDRip.x265", 30),
		candidate("brrip-h265-more", "1080p.BRRip.H.265", 31),
		candidate("remux-avc", "1080p.BDRemux.AVC", 2),
		candidate("imax-webrip", "IMAX.1080p.WEBRip.x264", 1),
	}
	want := []string{"imax-webrip", "remux-avc", "brrip-h265-more", "bdrip-x265", "bluray-x264", "webdl-hevc", "webdl-x264", "other-x265", "other-x264", "other-unknown-codec"}
	r := Rank(cs, Defaults())
	if got := ids(r); !reflect.DeepEqual(got, want) {
		t.Fatalf("order %v\nwant  %v", got, want)
	}
	if !reflect.DeepEqual(r.Reasons, []string{"IMAX_TIEBREAK"}) {
		t.Fatal(r.Reasons)
	}
	// IMAX leads only its own tier: a 4K IMAX remux leads 4K, but a 1080p
	// IMAX remux stays below a plain 4K WEBRip.
	cs = []Candidate{candidate("1080-imax-remux", "IMAX.1080p.REMUX.x265", 900), candidate("4k-webrip", "2160p.WEBRip.x264", 1), candidate("4k-imax-remux", "IMAX.2160p.REMUX.DV.HDR10.x265", 1), candidate("4k-remux", "2160p.REMUX.DV.HDR10.x265", 800)}
	if got := ids(Rank(cs, Defaults())); !reflect.DeepEqual(got, []string{"4k-imax-remux", "4k-remux", "4k-webrip", "1080-imax-remux"}) {
		t.Fatal(got)
	}
	cfg := Defaults()
	cfg.Ranking.PreferIMAX = false
	if got := ids(Rank(cs, cfg)); !reflect.DeepEqual(got, []string{"4k-remux", "4k-imax-remux", "4k-webrip", "1080-imax-remux"}) {
		t.Fatal(got)
	}
}

func TestCodecAndSourceParsing(t *testing.T) {
	for _, v := range []struct{ tag, codec, source string }{
		{"1080p.x265", "hevc", "unknown"},
		{"1080p.H.265", "hevc", "unknown"},
		{"1080p H 265-GRP", "hevc", "unknown"},
		{"1080p.HEVC", "hevc", "unknown"},
		{"1080p.x264", "avc", "unknown"},
		{"1080p.H264", "avc", "unknown"},
		{"1080p.AVC.REMUX", "avc", "remux"},
		{"1080p.AV1", "av1", "unknown"},
		{"1080p.XviD", "other", "unknown"},
		{"1080p.10bit", "unknown", "unknown"},
		{"1080p.BD-Remux", "unknown", "remux"},
		{"2160p.UHDRemux", "unknown", "remux"},
		{"1080p.BluRay.REMUX", "unknown", "remux"},
		{"1080p.BRRip", "unknown", "bluray"},
		{"1080p.WEB.H265", "hevc", "webdl"},
		{"1080p.WEB-Rip", "unknown", "webrip"},
	} {
		s := Normalize(candidate("x", v.tag, 1))
		if s.Codec != v.codec || s.Source != v.source {
			t.Errorf("%s: codec %s source %s, want %s %s", v.tag, s.Codec, s.Source, v.codec, v.source)
		}
	}
	for tag, want := range map[string]int{"UHD.BluRay.1080p.DoVi.HDR10.x265": 1080, "4K.HDR.2160p": 2160, "UHD.BluRay.x265": 2160, "8K.WEB-DL": 4320} {
		if got := val(Normalize(candidate("x", tag, 1)).Resolution, 0); got != want {
			t.Errorf("%s: resolution %d, want %d", tag, got, want)
		}
	}
	if got := Normalize(candidate("x", "2160p.DV.HDR10P.WEBRip", 1)).DynamicRange; !reflect.DeepEqual(got, []string{"dv", "hdr10plus"}) {
		t.Errorf("HDR10P: %v", got)
	}
	c := candidate("x", "1080p.x264", 1)
	c.Codec = "hevc"
	if s := Normalize(c); s.Codec != "hevc" || s.Evidence["codec"] != "provider" {
		t.Fatal(s)
	}
}

func TestDynamicTierCompatibility(t *testing.T) {
	cfg := Defaults()
	tier := func(tag string) int64 { return DynamicTier(Normalize(candidate("x", tag, 1)), cfg) }
	if tier("2160p.HDR10+") != 2 || tier("2160p.DV.HDR10+") != 5 {
		t.Fatal("HDR10+ must count as HDR10 on an HDR10 device")
	}
	cfg.Device.SupportsDV = false
	if tier("2160p.DV.HDR10") != 2 || tier("2160p.DV") != -1 {
		t.Fatal("DV fallback")
	}
}
