package server

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/amxv/stream-engine/pkg/engine"
	"github.com/amxv/stream-engine/pkg/torbox"
	"github.com/amxv/stream-engine/schemas"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const maxBody = 2_000_000
const maxUpstreamBody = 4_000_000

var titleID = regexp.MustCompile("^tt[0-9]+(:[0-9]+:[0-9]+)?$")
var seedPrefix = regexp.MustCompile("(?i)(?:^|[[:space:]|·])(?:👤|🌱|seeders?[[:space:]]*[:=]?)[[:space:]]*([0-9]+)(?:[^0-9]|$)")
var seedSuffix = regexp.MustCompile("(?i)\\b([0-9]+)[[:space:]]+seeds?\\b")

type Handler struct {
	TorBox     *torbox.Client
	PublicBase string
	Config     engine.Config
	Upstreams  []string
	FeedToken  string
	APIToken   string
	Private    bool
	Client     *http.Client
}

func FromEnv(private bool) (*Handler, error) {
	c := engine.Defaults()
	if raw := os.Getenv("STREAM_CONFIG_JSON"); raw != "" {
		var err error
		c, err = engine.ParseConfig([]byte(raw))
		if err != nil {
			return nil, errors.New("invalid STREAM_CONFIG_JSON")
		}
	}
	h := &Handler{Config: c, FeedToken: os.Getenv("STREAM_FEED_TOKEN"), APIToken: os.Getenv("STREAM_API_TOKEN"), Private: private}
	if private && (len(h.FeedToken) < 32 || len(h.APIToken) < 32 || h.FeedToken == h.APIToken || !regexp.MustCompile(`^[A-Za-z0-9_-]+$`).MatchString(h.FeedToken)) {
		return nil, errors.New("private mode requires distinct tokens of at least 32 characters and a URL-safe feed token")
	}
	for _, raw := range strings.Split(os.Getenv("STREAM_UPSTREAMS"), ",") {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && (private || u.Scheme != "http")) {
			return nil, errors.New("invalid upstream URL")
		}
		h.Upstreams = append(h.Upstreams, strings.TrimSuffix(strings.TrimRight(u.String(), "/"), "/manifest.json"))
	}
	if key := os.Getenv("TORBOX_API_KEY"); key != "" {
		if len(h.APIToken) < 32 || h.APIToken == key || h.FeedToken == key {
			return nil, errors.New("TorBox mode requires a distinct private API token")
		}
		base, e := url.Parse(os.Getenv("STREAM_PUBLIC_BASE_URL"))
		if e != nil || base.Host == "" || base.User != nil || base.RawQuery != "" || base.Fragment != "" || (base.Path != "" && base.Path != "/") || (base.Scheme != "https" && (private || base.Scheme != "http" || (base.Hostname() != "localhost" && base.Hostname() != "127.0.0.1" && base.Hostname() != "::1"))) {
			return nil, errors.New("TorBox mode requires a valid public HTTPS base URL (loopback HTTP allowed locally)")
		}
		h.TorBox = &torbox.Client{Key: key}
		h.PublicBase = strings.TrimRight(base.String(), "/")
	}
	if len(h.Upstreams) > 8 {
		return nil, errors.New("at most eight upstreams")
	}
	return h, nil
}
func matchSecret(got, want string) bool {
	return want != "" && subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}
func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, code string) {
	reply(w, status, map[string]string{"error": code})
}

var manifest = map[string]any{"id": "local.stream-engine", "version": "0.1.0", "name": "Stream Engine", "description": "Best quality first, then seeds. Operator-provided streams.", "resources": []string{"stream"}, "types": []string{"movie", "series"}, "catalogs": []any{}, "idPrefixes": []string{"tt"}}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.WriteHeader(204)
		return
	}
	path := r.URL.Path
	q := r.URL.Query()
	// Vercel rewrites use the single entrypoint and explicit query routing.
	// Direct local paths are also supported. No user-provided upstream URLs.
	var resource, typ, id, token string
	if path == "/api/stream" {
		resource = q.Get("resource")
		typ = q.Get("type")
		id = q.Get("id")
		token = q.Get("token")
		switch resource {
		case "torbox-play":
			path = "/torbox/play/" + q.Get("ticket")
		case "torbox-cache":
			path = "/v1/torbox/cache"
		case "health":
			path = "/healthz"
		case "schema":
			path = "/v1/schema"
		case "parse", "rank", "explain":
			path = "/v1/" + resource
		}
	} else {
		parts := strings.Split(strings.Trim(path, "/"), "/")
		if len(parts) >= 3 && parts[0] == "stremio" {
			token = parts[1]
			parts = parts[2:]
		}
		if len(parts) == 1 && parts[0] == "manifest.json" {
			resource = "manifest"
		}
		if len(parts) == 3 && parts[0] == "stream" && strings.HasSuffix(parts[2], ".json") {
			resource = "stream"
			typ = parts[1]
			id = strings.TrimSuffix(parts[2], ".json")
		}
	}
	if strings.HasPrefix(path, "/torbox/play/") {
		h.playTorBox(w, r, strings.TrimPrefix(path, "/torbox/play/"))
		return
	}
	if path == "/healthz" && r.Method == "GET" {
		reply(w, 200, map[string]any{"ok": true})
		return
	}
	if resource == "manifest" || resource == "stream" {
		if r.Method != "GET" {
			fail(w, 405, "METHOD_NOT_ALLOWED")
			return
		}
		if (h.Private || h.FeedToken != "") && !matchSecret(token, h.FeedToken) {
			fail(w, 401, "UNAUTHORIZED")
			return
		}
		if resource == "manifest" {
			reply(w, 200, manifest)
			return
		}
		if (typ != "movie" && typ != "series") || !titleID.MatchString(id) || (typ == "movie" && strings.Contains(id, ":")) || (typ == "series" && !strings.Contains(id, ":")) {
			fail(w, 400, "INVALID_ID")
			return
		}
		h.stream(w, r, typ, id)
		return
	}
	if (h.Private || h.APIToken != "") && (!strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") || !matchSecret(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), h.APIToken)) {
		fail(w, 401, "UNAUTHORIZED")
		return
	}
	if path == "/v1/torbox/cache" && r.Method == "POST" {
		h.cacheTorBox(w, r)
		return
	}
	if path == "/v1/schema" && r.Method == "GET" {
		a, _ := schemas.Raw("config")
		b, _ := schemas.Raw("candidate")
		reply(w, 200, map[string]json.RawMessage{"config": a, "candidate": b})
		return
	}
	if r.Method == "POST" && (path == "/v1/parse" || path == "/v1/rank" || path == "/v1/explain") {
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
		if err != nil {
			fail(w, 400, "INVALID_INPUT")
			return
		}
		if path == "/v1/parse" {
			c, err := engine.ParseCandidate(b)
			if err != nil {
				fail(w, 400, "INVALID_INPUT")
				return
			}
			reply(w, 200, engine.Normalize(c))
			return
		}
		cs, err := engine.ParseCandidates(b)
		if err != nil {
			fail(w, 400, "INVALID_INPUT")
			return
		}
		result := engine.Rank(cs, h.Config)
		if path == "/v1/explain" {
			reply(w, 200, engine.Explain(result))
		} else {
			reply(w, 200, engine.WithStreams(result))
		}
		return
	}
	fail(w, 404, "NOT_FOUND")
}
func (h *Handler) stream(w http.ResponseWriter, r *http.Request, typ, id string) {
	if len(h.Upstreams) == 0 {
		fail(w, 503, "NO_UPSTREAMS_CONFIGURED")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	client := h.Client
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	type outcome struct {
		c  []engine.Candidate
		ok bool
	}
	out := make([]outcome, len(h.Upstreams))
	var wg sync.WaitGroup
	for i, base := range h.Upstreams {
		wg.Add(1)
		go func(i int, base string) {
			defer wg.Done()
			req, err := http.NewRequestWithContext(ctx, "GET", base+"/stream/"+typ+"/"+id+".json", nil)
			if err != nil {
				return
			}
			req.Header.Set("User-Agent", "StreamEngine/0.1")
			req.Header.Set("Accept", "application/json")
			res, err := client.Do(req)
			if err != nil {
				return
			}
			defer res.Body.Close()
			if res.StatusCode != 200 {
				return
			}
			b, err := io.ReadAll(io.LimitReader(res.Body, maxUpstreamBody+1))
			if err != nil || len(b) > maxUpstreamBody {
				return
			}
			c, err := Adapt(b, fmt.Sprintf("provider-%d", i))
			if err == nil {
				out[i] = outcome{c, true}
			}
		}(i, base)
	}
	wg.Wait()
	success := false
	cs := []engine.Candidate{}
	for _, o := range out {
		if o.ok {
			success = true
			cs = append(cs, o.c...)
		}
	}
	if !success {
		fail(w, 502, "UPSTREAMS_UNAVAILABLE")
		return
	}
	if h.TorBox != nil && len(cs) > 0 {
		var err error
		cs, err = h.torboxCandidates(r.Context(), cs, typ)
		if err != nil {
			torboxFail(w, err)
			return
		}
	}
	result := engine.Rank(cs, h.Config)
	reply(w, 200, map[string]any{"streams": engine.Streams(result)})
}
func Adapt(b []byte, provider string) ([]engine.Candidate, error) {
	var raw struct {
		Streams []json.RawMessage `json:"streams"`
	}
	if err := json.Unmarshal(b, &raw); err != nil || raw.Streams == nil {
		return nil, errors.New("invalid upstream response")
	}
	result := []engine.Candidate{}
	seen := map[string]bool{}
	for _, item := range raw.Streams {
		var p map[string]any
		if json.Unmarshal(item, &p) != nil {
			continue
		}
		valid := false
		for _, k := range []string{"url", "infoHash", "externalUrl", "ytId"} {
			if s, ok := p[k].(string); ok && s != "" {
				valid = true
			}
		}
		if !valid {
			continue
		}
		// Canonical JSON keeps IDs stable across property order.
		canonical, _ := json.Marshal(p)
		id := fmt.Sprintf("%x", sha256.Sum256(append([]byte(provider+"\x00"), canonical...)))
		if seen[id] {
			continue
		}
		seen[id] = true
		c := engine.Candidate{ID: id, Availability: "unknown", Playback: p}
		if _, ok := p["infoHash"].(string); ok {
			c.Availability = "p2p"
		}
		desc, _ := p["description"].(string)
		if desc == "" {
			desc, _ = p["title"].(string)
		}
		name, _ := p["name"].(string)
		text := desc + "\n" + name
		m := seedPrefix.FindStringSubmatch(text)
		if m == nil {
			m = seedSuffix.FindStringSubmatch(text)
		}
		if m != nil {
			if n, err := strconv.ParseInt(m[1], 10, 64); err == nil && n >= 0 {
				c.Seeders = &n
			}
		}
		if hints, ok := p["behaviorHints"].(map[string]any); ok {
			c.Filename, _ = hints["filename"].(string)
			if n, ok := hints["videoSize"].(float64); ok && n >= 0 && n <= 9007199254740991 && n == float64(int64(n)) {
				v := int64(n)
				c.SizeBytes = &v
			}
		}
		if c.Filename == "" {
			c.Description = strings.SplitN(desc, "\n", 2)[0]
		}
		result = append(result, c)
	}
	return result, nil
}
