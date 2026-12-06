// Package torbox is a small adapter for an operator's TorBox account. It reads
// shared cache and library metadata and, on playback, adds a torrent only when
// TorBox already has it cached (add_only_if_cached). It never queues uncached
// downloads, removes torrents, or downloads media bytes itself.
package torbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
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

// APIError carries the HTTP status and TorBox's documented error code (for
// example DOWNLOAD_NOT_CACHED), never the response detail or request URL.
type APIError struct {
	Status int
	Code   string
}

var errorCode = regexp.MustCompile("^[A-Z_]{1,64}$")

func (e APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("TorBox HTTP %d %s", e.Status, e.Code)
	}
	return fmt.Sprintf("TorBox HTTP %d", e.Status)
}
func (c *Client) base() string {
	if c.Base == "" {
		return defaultBase
	}
	return c.Base
}
func (c *Client) get(ctx context.Context, endpoint string, q url.Values, out any, queryAuth bool) error {
	if c.Key == "" {
		return errors.New("TorBox key missing")
	}
	if queryAuth {
		q.Set("token", c.Key)
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, c.base()+"/"+endpoint+"?"+q.Encode(), nil)
	if e != nil {
		return errors.New("TorBox request invalid")
	}
	if !queryAuth {
		req.Header.Set("Authorization", "Bearer "+c.Key)
	}
	return c.do(req, out)
}

// post sends a multipart form, which is what createtorrent accepts.
func (c *Client) post(ctx context.Context, endpoint string, form map[string]string, out any) error {
	if c.Key == "" {
		return errors.New("TorBox key missing")
	}
	var body strings.Builder
	mw := multipart.NewWriter(&body)
	keys := []string{}
	for k := range form {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		if mw.WriteField(k, form[k]) != nil {
			return errors.New("TorBox request invalid")
		}
	}
	if mw.Close() != nil {
		return errors.New("TorBox request invalid")
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, c.base()+"/"+endpoint, strings.NewReader(body.String()))
	if e != nil {
		return errors.New("TorBox request invalid")
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return c.do(req, out)
}

// do never includes the request URL in errors: download requests carry the key.
func (c *Client) do(req *http.Request, out any) error {
	req.Header.Set("User-Agent", "StreamEngine/0.1")
	req.Header.Set("Accept", "application/json")
	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	res, e := client.Do(req)
	if e != nil {
		return errors.New("TorBox request failed")
	}
	defer res.Body.Close()
	b, e := io.ReadAll(io.LimitReader(res.Body, maxResponse+1))
	if e != nil || len(b) > maxResponse {
		return errors.New("TorBox response too large or unreadable")
	}
	var envelope struct {
		Success bool            `json:"success"`
		Error   string          `json:"error"`
		Data    json.RawMessage `json:"data"`
	}
	parsed := json.Unmarshal(b, &envelope) == nil
	if res.StatusCode != 200 {
		code := ""
		if parsed && errorCode.MatchString(envelope.Error) {
			code = envelope.Error
		}
		return APIError{Status: res.StatusCode, Code: code}
	}
	if !parsed || !envelope.Success || len(envelope.Data) == 0 || string(envelope.Data) == "null" {
		return errors.New("TorBox response unsuccessful")
	}
	if json.Unmarshal(envelope.Data, out) != nil {
		return errors.New("TorBox response invalid")
	}
	return nil
}

// MaxCacheHashes bounds one Cached call: ten concurrent 100-hash reads.
const MaxCacheHashes = 1000

// Cached checks each distinct valid hash once, using concurrent 100-hash
// batches. With files, each entry lists TorBox's cached file names and sizes.
// Any failed batch returns an error, never fabricated misses. A hit means
// TorBox can add the torrent instantly; playback still re-verifies the account.
func (c *Client) Cached(ctx context.Context, hashes []string, files bool) (map[string]CacheEntry, error) {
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
	if len(keys) > MaxCacheHashes {
		return nil, fmt.Errorf("at most %d distinct hashes", MaxCacheHashes)
	}
	batches := [][]string{}
	for i := 0; i < len(keys); i += 100 {
		batches = append(batches, keys[i:min(i+100, len(keys))])
	}
	results := make([]map[string]CacheEntry, len(batches))
	errs := make([]error, len(batches))
	var wg sync.WaitGroup
	for i, batch := range batches {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = c.get(ctx, "checkcached", url.Values{"hash": {strings.Join(batch, ",")}, "format": {"object"}, "list_files": {strconv.FormatBool(files)}}, &results[i], false)
		}()
	}
	wg.Wait()
	out := map[string]CacheEntry{}
	for i, batch := range batches {
		if errs[i] != nil {
			return nil, errs[i]
		}
		for key, row := range results[i] {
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

// Add puts an already-cached torrent into the account and returns its ID.
// add_only_if_cached makes TorBox refuse uncached torrents with HTTP 404
// DOWNLOAD_NOT_CACHED instead of starting a download. Adding a hash that is
// already in the account returns the existing torrent ID.
func (c *Client) Add(ctx context.Context, hash string) (int64, error) {
	hash = Hash(hash)
	if hash == "" {
		return 0, errors.New("invalid torrent hash")
	}
	var created struct {
		TorrentID *int64 `json:"torrent_id"`
		Hash      string `json:"hash"`
	}
	e := c.post(ctx, "createtorrent", map[string]string{"magnet": "magnet:?xt=urn:btih:" + hash, "add_only_if_cached": "true", "allow_zip": "false"}, &created)
	if e != nil {
		return 0, e
	}
	if created.TorrentID == nil || *created.TorrentID < 0 || (created.Hash != "" && Hash(created.Hash) != hash) {
		return 0, errors.New("TorBox did not return a ready torrent")
	}
	return *created.TorrentID, nil
}

// DownloadLink returns a fresh HTTPS CDN link. TorBox CDN links embed the
// account key, so the result is a credential: callers may hand it only to the
// player as a redirect target and must never log, store or list it.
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
	if e != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Fragment != "" || strings.EqualFold(u.Hostname(), "api.torbox.app") {
		return "", errors.New("unsafe TorBox download link")
	}
	return u.String(), nil
}
