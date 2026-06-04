package clipub

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCallForwardsActionAndAuth(t *testing.T) {
	var gotAuth, gotPath, gotMethod string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		gotMethod = r.Method
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "testkey", nil)
	raw, err := c.Call("docs", map[string]any{"topic": "share"})
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != "/api/v1/call" {
		t.Errorf("got %s %s, want POST /api/v1/call", gotMethod, gotPath)
	}
	if gotAuth != "Bearer testkey" {
		t.Errorf("auth = %q, want Bearer testkey", gotAuth)
	}
	if gotBody["action"] != "docs" || gotBody["topic"] != "share" {
		t.Errorf("body = %v, want action=docs topic=share", gotBody)
	}
	if string(raw) != `{"ok":true}` {
		t.Errorf("raw = %s", raw)
	}
}

func TestToolErrorDecodedToAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"code":"QUOTA_EXCEEDED","message":"limit reached","hint":"upgrade"}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "k", nil)
	_, err := c.Call("publish_static", nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("want *APIError, got %T: %v", err, err)
	}
	if apiErr.Code != "QUOTA_EXCEEDED" || apiErr.Status != http.StatusForbidden || apiErr.Hint != "upgrade" {
		t.Errorf("apiErr = %+v", apiErr)
	}
}

func TestNonToolErrorBecomesGenericError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("boom"))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "k", nil)
	_, err := c.Call("list_artifacts", nil)
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		t.Fatalf("did not want *APIError, got %+v", apiErr)
	}
	if err == nil {
		t.Fatal("want error")
	}
}

func TestPublishHitsPublishEndpoint(t *testing.T) {
	var gotPath string
	var gotBody publishRequestWire
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_, _ = w.Write([]byte(`{"artifact_id":"a1","slug":"s","url":"u","version":1}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "k", nil)
	_, err := c.Publish(PublishReq{Name: "Report", Mode: "static", Files: map[string]any{"index.html": "PGgxPg=="}})
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if gotPath != "/api/v1/publish" {
		t.Errorf("path = %s, want /api/v1/publish", gotPath)
	}
	if gotBody.Name != "Report" || gotBody.Files["index.html"] != "PGgxPg==" {
		t.Errorf("body = %+v", gotBody)
	}
}

func TestListAndSearchPaths(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.RequestURI())
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "k", nil)
	if _, err := c.ListArtifacts("report"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Search("sales", 5); err != nil {
		t.Fatal(err)
	}
	want := []string{"GET /api/v1/artifacts?query=report", "GET /api/v1/search?limit=5&q=sales"}
	if paths[0] != want[0] || paths[1] != want[1] {
		t.Errorf("paths = %v, want %v", paths, want)
	}
}

func TestFromEnv(t *testing.T) {
	t.Setenv("PUBLISHWITHAI_API_KEY", "")
	if _, err := FromEnv(); err == nil {
		t.Error("want error when API key unset")
	}
	t.Setenv("PUBLISHWITHAI_API_KEY", "secret")
	t.Setenv("PUBLISHWITHAI_BASE_URL", "")
	c, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if c.APIKey != "secret" || c.BaseURL != DefaultBaseURL {
		t.Errorf("c = %+v, want key=secret base=%s", c, DefaultBaseURL)
	}
	t.Setenv("PUBLISHWITHAI_BASE_URL", "http://localhost:8080/")
	c, _ = FromEnv()
	if c.BaseURL != "http://localhost:8080" {
		t.Errorf("base = %q, want trailing slash trimmed", c.BaseURL)
	}
}

// publishRequestWire mirrors the server's publishRequest for decoding in the test.
type publishRequestWire struct {
	Name  string         `json:"name"`
	Mode  string         `json:"mode"`
	Files map[string]any `json:"files"`
}
