package engine

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

var nonAlnum = regexp.MustCompile("[^a-z0-9]+")
var marker = regexp.MustCompile("(?i)(^|[^a-z0-9])(?:19[0-9]{2}|20[0-9]{2}|4320p|2160p|1080p|720p|480p|4k|8k|uhd)([^a-z0-9]|$)")
var imaxPrefix = regexp.MustCompile("(?i)(?:^|[^a-z0-9])imax(?:[ ._-]+enhanced)?[ ._-]*$")
var englishTrack = regexp.MustCompile("(?i)^(en|eng|english)([-_].+)?$")
var patterns = map[string]*regexp.Regexp{}

func init() {
	for _, p := range []string{"4320p", "2160p", "1080p", "720p", "480p", "8k", "4k|uhd", "dv|dolby[ ._-]+vision|dovi", hdr10Plus, "hdr", "sdr", "cam|hdcam|telesync|hdts", "screener|dvdscr", "(?:bd|uhd)[ ._-]?remux|remux", "blu[ ._-]?ray|bdrip|brrip", "web", "web[ ._-]?dl", "web[ ._-]?rip", "hdtv", "dvd|dvdrip", "(?:eng|english)[ ._-]+(?:subs?|subtitles?)|(?:subs?|subtitles?)[ ._-]+(?:eng|english)", "imax(?:[ ._-]+enhanced)?", "sample|trailer|featurette", codecHEVC, codecAVC, codecAV1, codecOther} {
		patterns[p] = regexp.MustCompile("(?i)(^|[^a-z0-9])(?:" + p + ")([^a-z0-9]|$)")
	}
}
func token(s, p string) bool { return patterns[p].MatchString(s) }

const hdr10Plus = "hdr10[+]|hdr10plus|hdr10p"

const (
	codecHEVC  = "[xh][ ._-]?265|hevc"
	codecAVC   = "[xh][ ._-]?264|avc"
	codecAV1   = "av1"
	codecOther = "xvid|divx|vp9|mpeg[ ._-]?2"
)

var hdr10 = regexp.MustCompile("(?i)(^|[^a-z0-9])hdr10([^a-z0-9+]|$)")

func suffix(raw, title string) string {
	if title != "" {
		canon := func(s string) string { return nonAlnum.ReplaceAllString(strings.ToLower(s), "") }
		t := canon(title)
		if t == "" {
			return ""
		}
		if !strings.HasPrefix(canon(raw), t) {
			return ""
		}
		count := 0
		for i, r := range raw {
			if r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
				count++
				if count == len(t) {
					return raw[i+1:]
				}
			}
		}
		return ""
	}
	loc := marker.FindStringIndex(raw)
	if loc == nil {
		return ""
	}
	start := loc[0]
	if m := imaxPrefix.FindStringIndex(raw[:start]); m != nil {
		start = m[0]
	}
	return raw[start:]
}
func Normalize(c Candidate) Stream {
	raw := c.Filename
	if raw == "" {
		raw = c.Description
	}
	tail := suffix(raw, c.Title)
	s := Stream{ID: c.ID, Source: "unknown", DynamicRange: []string{}, IMAX: "unknown", EnglishSubtitles: "unknown", SubtitleEvidence: "unknown", Availability: "unknown", Matched: c.Matched == nil || *c.Matched, Playback: map[string]any{}, Evidence: map[string]string{}}
	s.DebridProvider = c.DebridProvider
	maps.Copy(s.Playback, c.Playback)
	if c.Filename != "" {
		s.Filename = ptr(c.Filename)
	}
	field := func(key string, explicit, inferred bool) {
		e := "unknown"
		if explicit {
			e = "provider"
		} else if inferred {
			e = "filename"
		}
		s.Evidence[key] = e
	}
	// Explicit pixel heights win over 4K/UHD/8K aliases: "UHD BluRay 1080p" is 1080p.
	for _, r := range []struct {
		n int
		p string
	}{{4320, "4320p"}, {2160, "2160p"}, {1080, "1080p"}, {720, "720p"}, {480, "480p"}, {4320, "8k"}, {2160, "4k|uhd"}} {
		if token(tail, r.p) {
			s.Resolution = ptr(r.n)
			break
		}
	}
	field("resolution", c.resolutionSet || c.Resolution != nil, s.Resolution != nil)
	if c.resolutionSet || c.Resolution != nil {
		s.Resolution = c.Resolution
	}
	if token(tail, "dv|dolby[ ._-]+vision|dovi") {
		s.DynamicRange = append(s.DynamicRange, "dv")
	}
	if token(tail, hdr10Plus) {
		s.DynamicRange = append(s.DynamicRange, "hdr10plus")
	}
	if hdr10.MatchString(tail) {
		s.DynamicRange = append(s.DynamicRange, "hdr10")
	}
	if token(tail, "hdr") && !slices.Contains(s.DynamicRange, "hdr10") && !slices.Contains(s.DynamicRange, "hdr10plus") {
		s.DynamicRange = append(s.DynamicRange, "hdr")
	}
	if token(tail, "sdr") {
		s.DynamicRange = append(s.DynamicRange, "sdr")
	}
	field("dynamicRange", c.DynamicRange != nil, len(s.DynamicRange) > 0)
	if c.DynamicRange != nil {
		s.DynamicRange = slices.Clone(c.DynamicRange)
		if s.DynamicRange == nil {
			s.DynamicRange = []string{}
		}
	}
	for _, v := range []struct{ s, p string }{{"cam", "cam|hdcam|telesync|hdts"}, {"screener", "screener|dvdscr"}, {"remux", "(?:bd|uhd)[ ._-]?remux|remux"}, {"bluray", "blu[ ._-]?ray|bdrip|brrip"}, {"webdl", "web[ ._-]?dl"}, {"webrip", "web[ ._-]?rip"}, {"webdl", "web"}, {"hdtv", "hdtv"}, {"dvd", "dvd|dvdrip"}} {
		if token(tail, v.p) {
			s.Source = v.s
			break
		}
	}
	field("source", c.Source != "", s.Source != "unknown")
	if c.Source != "" {
		s.Source = c.Source
	}
	s.Codec = "unknown"
	for _, v := range []struct{ s, p string }{{"hevc", codecHEVC}, {"avc", codecAVC}, {"av1", codecAV1}, {"other", codecOther}} {
		if token(tail, v.p) {
			s.Codec = v.s
			break
		}
	}
	field("codec", c.Codec != "", s.Codec != "unknown")
	if c.Codec != "" {
		s.Codec = c.Codec
	}
	if token(tail, "imax(?:[ ._-]+enhanced)?") {
		s.IMAX = "yes"
	}
	field("imax", c.IMAX != "", s.IMAX == "yes")
	if c.IMAX != "" {
		s.IMAX = c.IMAX
	}
	if slices.ContainsFunc(c.SubtitleTracks, englishTrack.MatchString) {
		s.EnglishSubtitles = "yes"
		s.SubtitleEvidence = "provider"
	} else if c.SubtitleTracks != nil && c.SubtitleTracksComplete {
		s.EnglishSubtitles = "no"
		s.SubtitleEvidence = "provider"
	} else if c.EnglishSubtitles != "" && c.EnglishSubtitles != "unknown" {
		s.EnglishSubtitles = c.EnglishSubtitles
		s.SubtitleEvidence = c.SubtitleEvidence
		if s.SubtitleEvidence == "" {
			s.SubtitleEvidence = "provider"
		}
	} else if token(tail, "(?:eng|english)[ ._-]+(?:subs?|subtitles?)|(?:subs?|subtitles?)[ ._-]+(?:eng|english)") {
		s.EnglishSubtitles = "yes"
		s.SubtitleEvidence = "filename"
	}
	s.Evidence["englishSubtitles"] = s.SubtitleEvidence
	if c.Seeders != nil && *c.Seeders >= 0 {
		s.Seeders = c.Seeders
	}
	field("seeders", s.Seeders != nil, false)
	if c.SizeBytes != nil && *c.SizeBytes >= 0 {
		s.SizeBytes = c.SizeBytes
	}
	field("sizeBytes", s.SizeBytes != nil, false)
	if c.Availability != "" {
		s.Availability = c.Availability
	}
	field("availability", c.Availability != "", false)
	s.Matched = s.Matched && !token(tail, "sample|trailer|featurette")
	s.Identity = c.Identity
	if s.Identity == "" {
		if h, ok := s.Playback["infoHash"].(string); ok && h != "" {
			switch i := s.Playback["fileIdx"].(type) {
			case float64:
				if i >= 0 && i == float64(int64(i)) {
					s.Identity = fmt.Sprintf("torrent:%s:%d", strings.ToLower(h), int64(i))
				}
			case int:
				if i >= 0 {
					s.Identity = fmt.Sprintf("torrent:%s:%d", strings.ToLower(h), i)
				}
			}
		}
		if u, ok := s.Playback["url"].(string); s.Identity == "" && ok && u != "" {
			s.Identity = "url:" + u
		}
		if s.Identity == "" {
			s.Identity = "id:" + c.ID
		}
	}
	return s
}
