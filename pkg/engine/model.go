package engine

import (
	"encoding/json"
	"fmt"
	"github.com/amxv/stream-engine/schemas"
)

type Candidate struct {
	DebridProvider         string         `json:"debridProvider,omitempty"`
	ID                     string         `json:"id"`
	Filename               string         `json:"filename,omitempty"`
	Title                  string         `json:"title,omitempty"`
	Description            string         `json:"description,omitempty"`
	Resolution             *int           `json:"resolution,omitempty"`
	DynamicRange           []string       `json:"dynamicRange,omitempty"`
	Source                 string         `json:"source,omitempty"`
	Codec                  string         `json:"codec,omitempty"`
	IMAX                   string         `json:"imax,omitempty"`
	EnglishSubtitles       string         `json:"englishSubtitles,omitempty"`
	SubtitleEvidence       string         `json:"subtitleEvidence,omitempty"`
	SubtitleTracks         []string       `json:"subtitleTracks,omitempty"`
	SubtitleTracksComplete bool           `json:"subtitleTracksComplete,omitempty"`
	Seeders                *int64         `json:"seeders,omitempty"`
	SizeBytes              *int64         `json:"sizeBytes,omitempty"`
	Availability           string         `json:"availability,omitempty"`
	Matched                *bool          `json:"matched,omitempty"`
	Identity               string         `json:"identity,omitempty"`
	Playback               map[string]any `json:"playback,omitempty"`
	resolutionSet          bool
}
type Stream struct {
	DebridProvider   string            `json:"debridProvider,omitempty"`
	ID               string            `json:"id"`
	Filename         *string           `json:"filename"`
	Resolution       *int              `json:"resolution"`
	DynamicRange     []string          `json:"dynamicRange"`
	Source           string            `json:"source"`
	Codec            string            `json:"codec"`
	IMAX             string            `json:"imax"`
	EnglishSubtitles string            `json:"englishSubtitles"`
	SubtitleEvidence string            `json:"subtitleEvidence"`
	Seeders          *int64            `json:"seeders"`
	SizeBytes        *int64            `json:"sizeBytes"`
	Availability     string            `json:"availability"`
	Evidence         map[string]string `json:"evidence"`
	Identity         string            `json:"identity"`
	Matched          bool              `json:"matched"`
	Playback         map[string]any    `json:"playback"`
}
type Filter struct {
	ExcludeSources          []string `json:"excludeSources"`
	MinResolution           *int     `json:"minResolution"`
	MinSeeders              int64    `json:"minSeeders"`
	MaxSizeBytes            *int64   `json:"maxSizeBytes"`
	RequireEnglishSubtitles bool     `json:"requireEnglishSubtitles"`
	AllowUnknownSeeders     bool     `json:"allowUnknownSeeders"`
	AllowPending            bool     `json:"allowPending"`
}
type Ranking struct {
	Mode                   string `json:"mode"`
	PreferIMAX             bool   `json:"preferImax"`
	PreferEnglishSubtitles bool   `json:"preferEnglishSubtitles"`
	MaxResults             int    `json:"maxResults"`
}
type Device struct {
	SupportsDV        bool `json:"supportsDV"`
	SupportsHDR10     bool `json:"supportsHDR10"`
	SupportsHDR10Plus bool `json:"supportsHDR10Plus"`
	MaxResolution     int  `json:"maxResolution"`
}
type Config struct {
	Version int     `json:"version"`
	Filter  Filter  `json:"filter"`
	Ranking Ranking `json:"ranking"`
	Device  Device  `json:"device"`
}

func Defaults() Config {
	return Config{1, Filter{ExcludeSources: []string{"cam", "screener"}, MinSeeders: 1, AllowUnknownSeeders: true}, Ranking{"quality", true, true, 20}, Device{true, true, false, 2160}}
}
func ParseConfig(data []byte) (Config, error) {
	c := Defaults()
	if err := schemas.Validate("config", data); err != nil {
		return c, err
	}
	err := json.Unmarshal(data, &c)
	return c, err
}
func ParseCandidate(data []byte) (Candidate, error) {
	var c Candidate
	if err := schemas.Validate("candidate", data); err != nil {
		return c, err
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return c, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return c, err
	}
	_, c.resolutionSet = fields["resolution"]
	return c, nil
}
func ParseCandidates(data []byte) ([]Candidate, error) {
	var raw []json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, fmt.Errorf("expected candidate array")
	}
	out := make([]Candidate, 0, len(raw))
	seen := map[string]bool{}
	for _, b := range raw {
		c, err := ParseCandidate(b)
		if err != nil {
			return nil, err
		}
		if seen[c.ID] {
			return nil, fmt.Errorf("candidate IDs must be unique")
		}
		seen[c.ID] = true
		out = append(out, c)
	}
	return out, nil
}
func ptr[T any](v T) *T { return &v }
func val[T any](p *T, fallback T) T {
	if p != nil {
		return *p
	}
	return fallback
}
