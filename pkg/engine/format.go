package engine

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func Labels(s Stream) []string {
	a := []string{}
	if s.Resolution != nil {
		switch *s.Resolution {
		case 2160:
			a = append(a, "4K")
		case 4320:
			a = append(a, "8K")
		default:
			a = append(a, fmt.Sprintf("%dp", *s.Resolution))
		}
	}
	if s.IMAX == "yes" {
		a = append(a, "IMAX")
	}
	for _, v := range [][2]string{{"dv", "DV"}, {"hdr10plus", "HDR10+"}, {"hdr10", "HDR10"}, {"hdr", "HDR"}} {
		if slices.Contains(s.DynamicRange, v[0]) && !(v[0] == "hdr" && (slices.Contains(s.DynamicRange, "hdr10") || slices.Contains(s.DynamicRange, "hdr10plus"))) {
			a = append(a, v[1])
		}
	}
	if s.EnglishSubtitles == "yes" {
		if trusted(s) {
			a = append(a, "Eng subs")
		} else {
			a = append(a, "Eng subs?")
		}
	}
	return a
}

var sourceLabel = map[string]string{"remux": "Remux", "bluray": "BluRay", "webdl": "WEB-DL", "webrip": "WEBRip", "hdtv": "HDTV", "dvd": "DVD", "cam": "CAM", "screener": "Screener"}

func Format(s Stream, best bool) map[string]any {
	visual, detail := []string{}, []string{}
	// The debrid provider is not shown: every stream in a provider mode comes
	// from that provider, so a tag would repeat on every row.
	for _, l := range Labels(s) {
		if strings.HasPrefix(l, "Eng subs") {
			detail = append(detail, l)
		} else {
			visual = append(visual, l)
		}
	}
	if l := sourceLabel[s.Source]; l != "" {
		detail = append(detail, l)
	}
	if s.SizeBytes != nil {
		detail = append(detail, fmt.Sprintf("%.1f GB", float64(*s.SizeBytes)/1e9))
	}
	if s.Seeders != nil {
		detail = append(detail, fmt.Sprintf("%d seeds", *s.Seeders))
	}
	if len(visual) == 0 {
		visual = append(visual, "Unknown quality")
	}
	if best {
		visual = append([]string{"Best"}, visual...)
	}
	name := strings.Join(visual, " · ")
	desc := []string{}
	if len(detail) > 0 {
		desc = append(desc, strings.Join(detail, " · "))
	}
	if s.Filename != nil {
		desc = append(desc, *s.Filename)
	}
	out := map[string]any{}
	maps.Copy(out, s.Playback)
	hints := map[string]any{}
	if h, ok := out["behaviorHints"].(map[string]any); ok {
		maps.Copy(hints, h)
	}
	if s.Filename != nil {
		hints["filename"] = *s.Filename
	}
	if s.SizeBytes != nil {
		hints["videoSize"] = *s.SizeBytes
	}
	out["name"] = name
	out["description"] = strings.Join(desc, "\n")
	out["behaviorHints"] = hints
	return out
}
func Streams(r Result) []map[string]any {
	out := []map[string]any{}
	for i, s := range r.Results {
		out = append(out, Format(s, i == 0 && r.Config.Ranking.Mode != "seeders"))
	}
	return out
}

type FormattedResult struct {
	Result
	Streams []map[string]any `json:"streams"`
}

func WithStreams(r Result) FormattedResult { return FormattedResult{r, Streams(r)} }
