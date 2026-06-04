package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// recorder captures the method, path, and decoded body of the last request and
// replies with a canned JSON response.
type recorder struct {
	method, path string
	query        string
	body         map[string]any
	reply        string
}

func newRecorder(reply string) (*recorder, *httptest.Server) {
	rec := &recorder{reply: reply}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.method, rec.path, rec.query = r.Method, r.URL.Path, r.URL.RawQuery
		b, _ := io.ReadAll(r.Body)
		if len(b) > 0 {
			_ = json.Unmarshal(b, &rec.body)
		}
		_, _ = w.Write([]byte(rec.reply))
	}))
	return rec, srv
}

func TestShareCommand(t *testing.T) {
	rec, srv := newRecorder(`{"share_url":"https://x/p/tok"}`)
	defer srv.Close()
	out, _, err := runCmd(t, srv.URL, true, "share", "myslug", "--ttl", "24", "--to", "a@b.com")
	if err != nil {
		t.Fatal(err)
	}
	if rec.method != http.MethodPost || rec.path != "/api/v1/artifacts/myslug/share" {
		t.Errorf("got %s %s", rec.method, rec.path)
	}
	if rec.body["ttl_hours"] != float64(24) || rec.body["recipient_email"] != "a@b.com" {
		t.Errorf("body = %v", rec.body)
	}
	if strings.TrimSpace(out.String()) != "https://x/p/tok" {
		t.Errorf("human output = %q", out.String())
	}
}

func TestStatusResolvesSlugThenSetsPublished(t *testing.T) {
	// Two endpoints: GET /artifacts (resolve) and POST /call (set_published).
	var calls []string
	var publishedArg any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/api/v1/artifacts":
			_, _ = w.Write([]byte(`[{"artifact_id":"id-99","slug":"myslug"}]`))
		case "/api/v1/call":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["action"] != "set_published" || body["artifact_id"] != "id-99" {
				t.Errorf("call body = %v", body)
			}
			publishedArg = body["published"]
			_, _ = w.Write([]byte(`{"published":true}`))
		}
	}))
	defer srv.Close()

	out, _, err := runCmd(t, srv.URL, true, "status", "myslug", "--online")
	if err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 || calls[0] != "GET /api/v1/artifacts" || calls[1] != "POST /api/v1/call" {
		t.Errorf("calls = %v", calls)
	}
	if publishedArg != true {
		t.Errorf("published = %v, want true", publishedArg)
	}
	if !strings.Contains(out.String(), "online") {
		t.Errorf("human output = %q", out.String())
	}
}

func TestStatusRequiresExactlyOneFlag(t *testing.T) {
	_, _, err := runCmd(t, "http://unused", false, "status", "myslug")
	if err == nil || !strings.Contains(err.Error(), "exactly one") {
		t.Errorf("want exactly-one error, got %v", err)
	}
	_, _, err = runCmd(t, "http://unused", false, "status", "myslug", "--online", "--offline")
	if err == nil {
		t.Error("want error when both flags set")
	}
}

func TestListAndSearchPaths(t *testing.T) {
	rec, srv := newRecorder(`[]`)
	defer srv.Close()

	if _, _, err := runCmd(t, srv.URL, false, "list", "rep"); err != nil {
		t.Fatal(err)
	}
	if rec.path != "/api/v1/artifacts" || rec.query != "query=rep" {
		t.Errorf("list: %s?%s", rec.path, rec.query)
	}

	if _, _, err := runCmd(t, srv.URL, false, "search", "sales", "--limit", "3"); err != nil {
		t.Fatal(err)
	}
	if rec.path != "/api/v1/search" || !strings.Contains(rec.query, "q=sales") || !strings.Contains(rec.query, "limit=3") {
		t.Errorf("search: %s?%s", rec.path, rec.query)
	}
}

func TestDocsCallsDocsAction(t *testing.T) {
	rec, srv := newRecorder("# Authoring docs")
	defer srv.Close()
	out, _, err := runCmd(t, srv.URL, true, "docs", "share")
	if err != nil {
		t.Fatal(err)
	}
	if rec.path != "/api/v1/call" || rec.body["action"] != "docs" || rec.body["topic"] != "share" {
		t.Errorf("docs request: %s body=%v", rec.path, rec.body)
	}
	if !strings.Contains(out.String(), "Authoring docs") {
		t.Errorf("output = %q", out.String())
	}
}

func TestCallGenericArgParsing(t *testing.T) {
	rec, srv := newRecorder(`{"ok":1}`)
	defer srv.Close()
	_, _, err := runCmd(t, srv.URL, false,
		"call", "execute_sql",
		"--arg", "artifact_id=ab12",
		"--arg", "sql=SELECT 1",
		"--arg-json", "params=[7,8]")
	if err != nil {
		t.Fatal(err)
	}
	if rec.body["action"] != "execute_sql" || rec.body["artifact_id"] != "ab12" || rec.body["sql"] != "SELECT 1" {
		t.Errorf("body = %v", rec.body)
	}
	params, ok := rec.body["params"].([]any)
	if !ok || len(params) != 2 || params[0] != float64(7) {
		t.Errorf("params = %v (%T)", rec.body["params"], rec.body["params"])
	}
}

func TestCallRejectsMalformedArg(t *testing.T) {
	_, _, err := runCmd(t, "http://unused", false, "call", "docs", "--arg", "noequals")
	if err == nil || !strings.Contains(err.Error(), "invalid --arg") {
		t.Errorf("want invalid --arg error, got %v", err)
	}
}
