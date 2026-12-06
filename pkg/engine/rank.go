package engine

import (
	"cmp"
	"slices"
	"strings"
)

// sourceRank orders remux before BluRay/BDRip encodes before WEB-DL; WEBRip,
// HDTV, DVD and unknown share the next group. CAM and screeners (excluded by
// default) come last.
var sourceRank = map[string]int64{"remux": 3, "bluray": 2, "webdl": 1, "cam": -2, "screener": -1}

// codecRank orders HEVC before AVC; AV1, other and unknown codecs follow.
var codecRank = map[string]int64{"hevc": 2, "avc": 1}

func trusted(s Stream) bool { return s.SubtitleEvidence == "probe" || s.SubtitleEvidence == "provider" }

// DynamicTier is the device-compatible dynamic-range tier: DV with HDR10
// (HDR10+ counts as HDR10) 5, DV with generic HDR 4, DV 3, HDR10 2, generic
// HDR 1, SDR or unknown 0, and -1 when no tagged layer can play on the device.
func DynamicTier(s Stream, c Config) int64 {
	d := func(v string) bool { return slices.Contains(s.DynamicRange, v) }
	dv := d("dv") && c.Device.SupportsDV
	hdr10 := d("hdr10") && c.Device.SupportsHDR10 || d("hdr10plus") && (c.Device.SupportsHDR10 || c.Device.SupportsHDR10Plus)
	hdr := d("hdr") && c.Device.SupportsHDR10
	switch {
	case dv && hdr10:
		return 5
	case dv && hdr:
		return 4
	case dv:
		return 3
	case hdr10:
		return 2
	case hdr:
		return 1
	case d("sdr") || len(s.DynamicRange) == 0:
		return 0
	}
	return -1
}

// QualityKey compares descending: resolution (unknown last), dynamic-range tier
// at 4K and above, IMAX, source, codec, seeds, English subtitles.
func QualityKey(s Stream, c Config) []int64 {
	var dynamic, imax, sub int64
	resolution := int64(val(s.Resolution, 0))
	if resolution >= 2160 {
		dynamic = DynamicTier(s, c)
	}
	if c.Ranking.PreferIMAX && s.IMAX == "yes" {
		imax = 1
	}
	if c.Ranking.PreferEnglishSubtitles && s.EnglishSubtitles == "yes" {
		if trusted(s) {
			sub = 2
		} else if s.SubtitleEvidence == "filename" {
			sub = 1
		}
	}
	return []int64{resolution, dynamic, imax, sourceRank[s.Source], codecRank[s.Codec], val(s.Seeders, int64(-1)), sub}
}

var keyReasons = []string{"BEST_RESOLUTION", "PREFERRED_DYNAMIC_RANGE", "IMAX_TIEBREAK", "PREFERRED_SOURCE", "PREFERRED_CODEC", "SEEDER_TIEBREAK", "ENGLISH_SUBTITLES_TIEBREAK"}

func Exclusion(s Stream, c Config) []string {
	f := c.Filter
	out := []string{}
	if !s.Matched {
		out = append(out, "MISMATCH_OR_EXTRA")
	}
	if slices.Contains(f.ExcludeSources, s.Source) {
		out = append(out, "EXCLUDED_SOURCE_"+strings.ToUpper(s.Source))
	}
	if s.Resolution != nil && *s.Resolution > c.Device.MaxResolution {
		out = append(out, "UNSUPPORTED_RESOLUTION")
	}
	if f.MinResolution != nil && val(s.Resolution, 0) < *f.MinResolution {
		out = append(out, "BELOW_MIN_RESOLUTION")
	}
	if DynamicTier(s, c) < 0 {
		out = append(out, "UNSUPPORTED_DYNAMIC_RANGE")
	}
	if s.Availability == "unavailable" || s.Availability == "pending" && !f.AllowPending {
		out = append(out, "UNAVAILABLE")
	}
	if s.Availability == "p2p" || s.Availability == "unknown" {
		if s.Seeders == nil && !f.AllowUnknownSeeders {
			out = append(out, "UNKNOWN_SEEDERS")
		}
		if s.Seeders != nil && *s.Seeders < f.MinSeeders {
			reason := "BELOW_MIN_SEEDERS"
			if *s.Seeders == 0 {
				reason = "ZERO_SEEDERS"
			}
			out = append(out, reason)
		}
	}
	if f.MaxSizeBytes != nil && s.SizeBytes != nil && *s.SizeBytes > *f.MaxSizeBytes {
		out = append(out, "ABOVE_MAX_SIZE")
	}
	if f.RequireEnglishSubtitles && (s.EnglishSubtitles != "yes" || !trusted(s)) {
		out = append(out, "ENGLISH_SUBTITLES_NOT_VERIFIED")
	}
	return out
}
func availability(s Stream) int {
	if s.Availability == "ready" || s.Availability == "p2p" && val(s.Seeders, int64(0)) > 0 {
		return 2
	}
	if s.Availability == "pending" {
		return 0
	}
	return 1
}

type Excluded struct {
	ID      string   `json:"id"`
	Reasons []string `json:"reasons"`
}
type Warning struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}
type Result struct {
	Version    int        `json:"version"`
	SelectedID *string    `json:"selectedId"`
	Reasons    []string   `json:"reasons"`
	Results    []Stream   `json:"results"`
	Excluded   []Excluded `json:"excluded"`
	Warnings   []Warning  `json:"warnings"`
	Config     Config     `json:"config"`
}

func Rank(input []Candidate, c Config) Result {
	r := Result{Version: 1, Reasons: []string{}, Results: []Stream{}, Excluded: []Excluded{}, Warnings: []Warning{}, Config: c}
	warn := func(s Stream, reason string) { r.Warnings = append(r.Warnings, Warning{s.ID, reason}) }
	exclude := func(s Stream, reason ...string) { r.Excluded = append(r.Excluded, Excluded{s.ID, reason}) }
	eligible := []Stream{}
	for _, x := range input {
		s := Normalize(x)
		if reasons := Exclusion(s, c); len(reasons) > 0 {
			exclude(s, reasons...)
			continue
		}
		if s.Seeders == nil && s.Availability != "ready" {
			warn(s, "UNKNOWN_SEEDERS")
		}
		if s.Resolution == nil {
			warn(s, "UNKNOWN_RESOLUTION")
		}
		if s.SizeBytes == nil && c.Filter.MaxSizeBytes != nil {
			warn(s, "UNKNOWN_SIZE")
		}
		eligible = append(eligible, s)
	}
	quality := func(a, b Stream) int {
		if n := slices.Compare(QualityKey(b, c), QualityKey(a, c)); n != 0 {
			return n
		}
		return cmp.Compare(a.ID, b.ID)
	}
	best := func(a, b Stream) int {
		if n := cmp.Compare(availability(b), availability(a)); n != 0 {
			return n
		}
		return quality(a, b)
	}
	seed := func(a, b Stream) int {
		if n := cmp.Compare(val(b.Seeders, int64(-1)), val(a.Seeders, int64(-1))); n != 0 {
			return n
		}
		return quality(a, b)
	}
	slices.SortFunc(eligible, best)
	seen := map[string]bool{}
	all := []Stream{}
	for _, s := range eligible {
		if seen[s.Identity] {
			exclude(s, "DUPLICATE")
			continue
		}
		seen[s.Identity] = true
		all = append(all, s)
	}
	if len(all) > 0 && c.Ranking.Mode != "seeders" {
		reason := "ONLY_ELIGIBLE"
		if len(all) > 1 {
			if availability(all[0]) != availability(all[1]) {
				reason = "PREFERRED_AVAILABILITY"
			} else {
				reason = "STABLE_ID_TIEBREAK"
				a, b := QualityKey(all[0], c), QualityKey(all[1], c)
				for i := range a {
					if a[i] != b[i] {
						reason = keyReasons[i]
						break
					}
				}
			}
		}
		r.Reasons = append(r.Reasons, reason)
	}
	if c.Ranking.Mode == "seeders" {
		slices.SortFunc(all, seed)
		if len(all) > 0 {
			r.Reasons = append(r.Reasons, "SEEDER_ORDER")
		}
	}
	limit := min(len(all), max(c.Ranking.MaxResults, 0))
	for _, s := range all[limit:] {
		exclude(s, "RESULT_LIMIT")
	}
	r.Results = all[:limit]
	if len(r.Results) > 0 {
		r.SelectedID = ptr(r.Results[0].ID)
		if availability(r.Results[0]) < 2 {
			warn(r.Results[0], "PLAYABILITY_UNCONFIRMED")
		}
	}
	slices.SortFunc(r.Excluded, func(a, b Excluded) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(r.Warnings, func(a, b Warning) int {
		if n := cmp.Compare(a.ID, b.ID); n != 0 {
			return n
		}
		return cmp.Compare(a.Reason, b.Reason)
	})
	return r
}

type ExplanationItem struct {
	ID           string            `json:"id"`
	Rank         int               `json:"rank"`
	Labels       []string          `json:"labels"`
	RankKey      []int64           `json:"rankKey"`
	Evidence     map[string]string `json:"evidence"`
	Availability string            `json:"availability"`
}
type Explanation struct {
	Version    int               `json:"version"`
	SelectedID *string           `json:"selectedId"`
	Reasons    []string          `json:"reasons"`
	Results    []ExplanationItem `json:"results"`
	Excluded   []Excluded        `json:"excluded"`
	Warnings   []Warning         `json:"warnings"`
	Config     Config            `json:"config"`
}

func Explain(r Result) Explanation {
	items := []ExplanationItem{}
	for i, s := range r.Results {
		items = append(items, ExplanationItem{s.ID, i + 1, Labels(s), QualityKey(s, r.Config), s.Evidence, s.Availability})
	}
	return Explanation{r.Version, r.SelectedID, r.Reasons, items, r.Excluded, r.Warnings, r.Config}
}
