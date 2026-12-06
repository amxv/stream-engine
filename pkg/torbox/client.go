// Package torbox is a small, read-only adapter for an operator's TorBox library
// and cache metadata. It never adds, queues, removes, or downloads torrents.
package torbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const defaultBase = "https://api.torbox.app/v1/api/torrents"
const maxResponse = 8 << 20

var hashPattern = regexp.MustCompile("^[0-9a-fA-F]{40}$")

func Hash(s string) string {
	if !hashPattern.MatchString(s) {
		return ""
	}
	return strings.ToLower(s)
}

type Client struct {
	Key  string
	Base string
	HTTP *http.Client
}
type File struct {
	ID        *int64 `json:"id"`
	Name      string `json:"name"`
	ShortName string `json:"short_name"`
	Size      int64  `json:"size"`
	MimeType  string `json:"mimetype"`
}
type Torrent struct {
	ID       *int64 `json:"id"`
	Hash     string `json:"hash"`
	Name     string `json:"name"`
	Finished bool   `json:"download_finished"`
	Present  bool   `json:"download_present"`
	Files    []File `json:"files"`
	Seeders  *int64 `json:"seeders"`
}
type CacheEntry struct {
	Hash  string `json:"hash"`
	Name  string `json:"name"`
	Size  int64  `json:"size"`
	Files []File `json:"files"`
}
type APIError struct{ Status int }

func (e APIError) Error() string { return fmt.Sprintf("TorBox HTTP %d", e.Status) }
func (c *Client) get(ctx context.Context, endpoint string, q url.Values, out any, queryAuth bool) error {
	if c.Key == "" {
		return errors.New("TorBox key missing")
	}
	base := c.Base
	if base == "" {
		base = defaultBase
	}
	if queryAuth {
		q.Set("token", c.Key)
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, base+"/"+endpoint+"?"+q.Encode(), nil)
	if e != nil {
		return errors.New("TorBox request invalid")
	}
	if !queryAuth {
		req.Header.Set("Authorization", "Bearer "+c.Key)
	}
	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	res, e := client.Do(req)
	if e != nil {
		return errors.New("TorBox request failed")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return APIError{res.StatusCode}
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, maxResponse+1))
	if e != nil || len(b) > maxResponse {
		return errors.New("TorBox response too large or unreadable")
	}
	var envelope struct {
		Success bool            `json:"success"`
		Data    json.RawMessage `json:"data"`
	}
	if json.Unmarshal(b, &envelope) != nil || !envelope.Success || len(envelope.Data) == 0 || string(envelope.Data) == "null" {
		return errors.New("TorBox response unsuccessful")
	}
	if json.Unmarshal(envelope.Data, out) != nil {
		return errors.New("TorBox response invalid")
	}
	return nil
}

// Cached checks each distinct valid hash once, using bounded batches. A failed
// batch returns an error, not fabricated misses. This is advisory metadata.
func (c *Client) Cached(ctx context.Context, hashes []string) (map[string]CacheEntry, error) {
	keys := []string{}
	seen := map[string]bool{}
	for _, h := range hashes {
		h = Hash(h)
		if h != "" && !seen[h] {
			seen[h] = true
			keys = append(keys, h)
		}
	}
	slices.Sort(keys)
	if len(keys) > 500 {
		return nil, errors.New("at most 500 distinct hashes")
	}
	out := map[string]CacheEntry{}
	for i := 0; i < len(keys); i += 100 {
		batch := keys[i:min(i+100, len(keys))]
		var rows map[string]CacheEntry
		e := c.get(ctx, "checkcached", url.Values{"hash": {strings.Join(batch, ",")}, "format": {"object"}, "list_files": {"false"}}, &rows, false)
		if e != nil {
			return nil, e
		}
		for key, row := range rows {
			h := Hash(key)
			if h != "" && slices.Contains(batch, h) && (row.Hash == "" || Hash(row.Hash) == h) {
				row.Hash = h
				out[h] = row
			}
		}
	}
	return out, nil
}

// Library reads the account's existing torrent entries in bounded pages.
// No cache bypass on discovery: TorBox already caches account lists.
func (c *Client) Library(ctx context.Context) ([]Torrent, error) {
	const pageSize = 1000
	out := []Torrent{}
	for page := 0; page < 5; page++ {
		var rows []Torrent
		e := c.get(ctx, "mylist", url.Values{"offset": {strconv.Itoa(page * pageSize)}, "limit": {strconv.Itoa(pageSize)}, "files": {"true"}}, &rows, false)
		if e != nil {
			return nil, e
		}
		out = append(out, rows...)
		if len(rows) < pageSize {
			return out, nil
		}
	}
	return nil, errors.New("TorBox library exceeds 5000-entry safety limit")
}
func (c *Client) Torrent(ctx context.Context, id int64) (Torrent, error) {
	var t Torrent
	if id < 0 {
		return t, errors.New("invalid torrent id")
	}
	e := c.get(ctx, "mylist", url.Values{"id": {strconv.FormatInt(id, 10)}, "bypass_cache": {"true"}, "files": {"true"}}, &t, false)
	if e != nil {
		return t, e
	}
	if t.ID == nil || *t.ID != id {
		return t, errors.New("TorBox torrent identity mismatch")
	}
	return t, nil
}

// DownloadLink returns a fresh CDN link. The API key is server-side only.
func (c *Client) DownloadLink(ctx context.Context, torrentID, fileID int64) (string, error) {
	var link string
	if torrentID < 0 || fileID < 0 {
		return "", errors.New("invalid TorBox file identity")
	}
	e := c.get(ctx, "requestdl", url.Values{"torrent_id": {strconv.FormatInt(torrentID, 10)}, "file_id": {strconv.FormatInt(fileID, 10)}, "redirect": {"false"}}, &link, true)
	if e != nil {
		return "", e
	}
	u, e := url.Parse(link)
	if e != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || strings.Contains(link, c.Key) || strings.Contains(u.Query().Encode(), url.QueryEscape(c.Key)) || strings.EqualFold(u.Hostname(), "api.torbox.app") {
		return "", errors.New("unsafe TorBox download link")
	}
	return u.String(), nil
}
