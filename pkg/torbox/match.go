package torbox

import (
	"path"
	"slices"
	"strings"
)

func Video(f File) bool {
	if f.ID == nil || *f.ID < 0 || f.Size <= 0 {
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
