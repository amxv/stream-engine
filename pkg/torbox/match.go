package torbox

import (
	"path"
	"slices"
	"strings"
)

// Video reports whether a file is a non-sample video by name and size. Cache
// listings and account files share this test; account playback additionally
// requires a real TorBox file ID on the matched file.
func Video(f File) bool {
	if f.Size <= 0 {
		return false
	}
	name := strings.ToLower(path.Base(strings.ReplaceAll(f.Name, "\\", "/")))
	if name == "." || name == "" {
		name = strings.ToLower(f.ShortName)
	}
	if strings.HasPrefix(name, "sample.") || strings.HasPrefix(name, "sample-") || strings.Contains(name, ".sample.") {
		return false
	}
	return slices.Contains([]string{".mkv", ".mp4", ".m4v", ".mov", ".webm", ".avi", ".ts", ".m2ts"}, path.Ext(name))
}
func basename(s string) string { return path.Base(strings.ReplaceAll(s, "\\", "/")) }
func full(s string) string     { return strings.TrimPrefix(strings.ReplaceAll(s, "\\", "/"), "./") }

// MatchFile never interprets Stremio fileIdx as TorBox file ID. Full path first,
// then exact unique basename. Movie-only single video fallback if no filename.
// Any ambiguity returns no match, so no link is ever issued for it.
func MatchFile(files []File, filename string, allowSingle bool) (File, bool) {
	videos := []File{}
	for _, f := range files {
		if Video(f) {
			videos = append(videos, f)
		}
	}
	if filename == "" {
		if allowSingle && len(videos) == 1 {
			return videos[0], true
		}
		return File{}, false
	}
	exact := []File{}
	for _, f := range videos {
		if full(f.Name) == full(filename) {
			exact = append(exact, f)
		}
	}
	if len(exact) == 1 {
		return exact[0], true
	}
	if len(exact) > 1 {
		return File{}, false
	}
	matches := []File{}
	for _, f := range videos {
		if basename(f.Name) == basename(filename) || f.ShortName == basename(filename) {
			matches = append(matches, f)
		}
	}
	if len(matches) == 1 {
		return matches[0], true
	}
	return File{}, false
}
