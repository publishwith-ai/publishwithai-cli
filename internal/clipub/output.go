package clipub

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

// IsTTY reports whether w is a terminal (an *os.File backed by a TTY).
func IsTTY(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

// Render writes either the raw JSON or a human-readable summary.
//
// Raw JSON is written verbatim (with a trailing newline) when jsonFlag is set or
// the destination is not a TTY — so an agent piping the output gets parseable
// JSON. On a TTY without --json, the human line is written instead.
func Render(w io.Writer, raw json.RawMessage, human string, jsonFlag, isTTY bool) {
	if jsonFlag || !isTTY {
		w.Write(raw)
		if n := len(raw); n == 0 || raw[n-1] != '\n' {
			fmt.Fprintln(w)
		}
		return
	}
	fmt.Fprintln(w, human)
}
