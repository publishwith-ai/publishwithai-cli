package clipub

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPackDir(t *testing.T) {
	root := t.TempDir()
	htmlContent := []byte("<h1>Hi</h1>")
	pngContent := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x01, 0x02}
	mustWrite(t, filepath.Join(root, "index.html"), htmlContent)
	mustWrite(t, filepath.Join(root, "assets", "logo.png"), pngContent)
	mustWrite(t, filepath.Join(root, "build.exe"), []byte("MZ"))      // disallowed
	mustWrite(t, filepath.Join(root, ".DS_Store"), []byte("junk"))    // dotfile
	mustWrite(t, filepath.Join(root, ".git", "HEAD"), []byte("ref:")) // dotdir content

	files, skipped, err := PackDir(root)
	if err != nil {
		t.Fatalf("PackDir: %v", err)
	}

	// Allowed files present, base64-encoded, round-tripping to the originals.
	assertRoundTrip(t, files, "index.html", htmlContent)
	assertRoundTrip(t, files, "assets/logo.png", pngContent) // nested slash path preserved

	if _, ok := files["build.exe"]; ok {
		t.Error("build.exe should be skipped, not packed")
	}
	if _, ok := files[".DS_Store"]; ok {
		t.Error("dotfile should not be packed")
	}
	if len(files) != 2 {
		t.Errorf("packed %d files, want 2: %v", len(files), keys(files))
	}
	if !reflect.DeepEqual(skipped, []string{"build.exe"}) {
		t.Errorf("skipped = %v, want [build.exe]", skipped)
	}
}

func mustWrite(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertRoundTrip(t *testing.T, files map[string]any, name string, want []byte) {
	t.Helper()
	v, ok := files[name]
	if !ok {
		t.Fatalf("%s not packed", name)
	}
	dec, err := base64.StdEncoding.DecodeString(v.(string))
	if err != nil {
		t.Fatalf("%s not valid base64: %v", name, err)
	}
	if string(dec) != string(want) {
		t.Errorf("%s decoded = %q, want %q", name, dec, want)
	}
}

func keys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
