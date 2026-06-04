package clipub

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestRender(t *testing.T) {
	raw := json.RawMessage(`{"url":"https://x/a/s/"}`)
	human := "published Report -> https://x/a/s/ (v1)"

	cases := []struct {
		name     string
		jsonFlag bool
		isTTY    bool
		want     string
	}{
		{"tty human", false, true, human + "\n"},
		{"tty json flag", true, true, string(raw) + "\n"},
		{"piped defaults to json", false, false, string(raw) + "\n"},
		{"piped json flag", true, false, string(raw) + "\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			Render(&buf, raw, human, tc.jsonFlag, tc.isTTY)
			if buf.String() != tc.want {
				t.Errorf("got %q, want %q", buf.String(), tc.want)
			}
		})
	}
}

func TestRenderAddsTrailingNewlineOnce(t *testing.T) {
	var buf bytes.Buffer
	Render(&buf, json.RawMessage("{}\n"), "", true, false)
	if buf.String() != "{}\n" {
		t.Errorf("got %q, want single trailing newline", buf.String())
	}
}
