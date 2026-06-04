package clipub

import (
	"encoding/base64"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// PackDir walks root and returns a files map suitable for POST /api/v1/publish.
//
// Every file is base64-encoded — unconditionally, not just binaries — because
// the server decodes each string value by trying base64 first and falling back
// to raw text; always encoding removes that ambiguity (a short text file whose
// content happens to be valid base64 would otherwise be misdecoded).
//
// Directories and dotfiles are skipped silently. Files whose extension is not in
// the allowlist are skipped and returned in `skipped` (relative, slash paths) so
// the caller can report them. Paths are relativized to root and slash-separated.
func PackDir(root string) (files map[string]any, skipped []string, err error) {
	files = map[string]any{}
	walkErr := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// Skip dot-directories (.git, .github, ...) entirely — VCS/tooling
			// noise, never artifact content. Never skip the root itself.
			if p != root && strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if !allowedExt[strings.ToLower(filepath.Ext(rel))] {
			skipped = append(skipped, rel)
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		files[rel] = base64.StdEncoding.EncodeToString(b)
		return nil
	})
	if walkErr != nil {
		return nil, nil, walkErr
	}
	sort.Strings(skipped)
	return files, skipped, nil
}
