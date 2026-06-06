package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/publishwith-ai/publishwithai-cli/internal/clipub"
)

// runCmd builds a root wired to the given server and runs it with args.
// out/errOut capture command output; isTTY controls human vs JSON rendering.
func runCmd(t *testing.T, serverURL string, isTTY bool, args ...string) (out, errOut *bytes.Buffer, err error) {
	t.Helper()
	out, errOut = &bytes.Buffer{}, &bytes.Buffer{}
	a := &app{
		newClient: func() (*clipub.Client, error) { return clipub.NewClient(serverURL, "k", nil), nil },
		out:       out,
		errOut:    errOut,
		isTTY:     isTTY,
	}
	root := newRootCmd(a)
	root.SetArgs(args)
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	return out, errOut, root.Execute()
}

func TestPublishUpsertsAndPrintsURL(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<h1>Hi</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}

	var body struct {
		Name  string         `json:"name"`
		Mode  string         `json:"mode"`
		Files map[string]any `json:"files"`
	}
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = w.Write([]byte(`{"artifact_id":"a1","slug":"hi","url":"https://x/a/hi/","version":1}`))
	}))
	defer srv.Close()

	// Piped (isTTY=false) → raw JSON output.
	out, _, err := runCmd(t, srv.URL, false, "publish", dir, "--name", "Report")
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	if path != "/api/v1/publish" {
		t.Errorf("path = %s", path)
	}
	if body.Name != "Report" || body.Mode != "static" {
		t.Errorf("body name/mode = %q/%q", body.Name, body.Mode)
	}
	dec, _ := base64.StdEncoding.DecodeString(body.Files["index.html"].(string))
	if string(dec) != "<h1>Hi</h1>" {
		t.Errorf("file content = %q", dec)
	}
	if !strings.Contains(out.String(), `"url":"https://x/a/hi/"`) {
		t.Errorf("piped output should be raw JSON, got %q", out.String())
	}
}

func TestPublishHumanOutputOnTTY(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "index.html"), []byte("x"), 0o644)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"url":"https://x/a/hi/","version":2}`))
	}))
	defer srv.Close()

	out, _, err := runCmd(t, srv.URL, true, "publish", dir, "--name", "Report")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(out.String()); got != "published Report -> https://x/a/hi/ (v2)" {
		t.Errorf("human output = %q", got)
	}
}

func TestPublishEmptyDirErrorsBeforeRequest(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "build.exe"), []byte("MZ"), 0o644) // disallowed only

	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer srv.Close()

	_, errOut, err := runCmd(t, srv.URL, false, "publish", dir, "--name", "Report")
	if err == nil {
		t.Fatal("want error for a dir with no publishable files")
	}
	if called {
		t.Error("no HTTP request should be made when there are no files")
	}
	if !strings.Contains(errOut.String(), "skip build.exe") {
		t.Errorf("skipped file should be reported on stderr, got %q", errOut.String())
	}
}

func TestPublishRequiresName(t *testing.T) {
	dir := t.TempDir()
	_, _, err := runCmd(t, "http://unused", false, "publish", dir)
	if err == nil || !strings.Contains(err.Error(), "name") {
		t.Errorf("want required-name error, got %v", err)
	}
}
