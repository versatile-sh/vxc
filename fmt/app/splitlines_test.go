package app_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/fmt/app"
)

var longSignature = "package p\n\nfunc L(" + strings.Repeat("aaaaaaaaaa int, ", 11) + "z int) {\n}\n"

func TestTheLanguageServerSplitsLongLinesAsTheFilesRunDoes(t *testing.T) {
	for _, extra := range []string{"", "settings:\n  gofumpt:\n    extra:\n      clothe-returns: true\n"} {
		tr := newTree(t, map[string]string{"l.go": longSignature, ".vxfmt.yml": "enable: [gofumpt]\n" + extra})
		uri := "file://" + filepath.Join(tr.dir, "l.go")
		doc := map[string]any{"uri": uri, "text": longSignature}
		var in strings.Builder
		for _, m := range []map[string]any{
			{"id": 1, "method": "initialize", "params": map[string]any{}},
			{"method": "textDocument/didOpen", "params": map[string]any{"textDocument": doc}},
			{"id": 2, "method": "textDocument/formatting", "params": map[string]any{"textDocument": map[string]any{"uri": uri}}},
			{"id": 3, "method": "shutdown"},
			{"method": "exit"},
		} {
			m["jsonrpc"] = "2.0"
			b, err := json.Marshal(m)
			if err != nil {
				t.Fatal(err)
			}
			fmt.Fprintf(&in, "Content-Length: %d\r\n\r\n%s", len(b), b)
		}
		for value, edits := range map[string]bool{"": false, "on": true} {
			t.Setenv("GOFUMPT_SPLIT_LONG_LINES", value)
			var out, errOut bytes.Buffer
			if err := app.Main([]string{"lsp"}, strings.NewReader(in.String()), &out, &errOut, os.Getenv); err != nil {
				t.Fatalf("%v: %s", err, &errOut)
			}
			if got := strings.Contains(out.String(), "newText"); got != edits {
				t.Errorf("extra %q, split lines %q: edits %v, want %v: %s", extra, value, got, edits, &out)
			}
		}
	}
}
