package lsp_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/format"
	"io"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/fmt/lsp"
)

func msg(id int, method string, params any) string {
	m := map[string]any{"jsonrpc": "2.0", "method": method, "params": params}
	if id > 0 {
		m["id"] = id
	}
	b, _ := json.Marshal(m)
	return fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(b), b)
}

func replies(t *testing.T, out []byte) map[int]json.RawMessage {
	t.Helper()
	got := map[int]json.RawMessage{}
	r := bufio.NewReader(bytes.NewReader(out))
	for {
		line, err := r.ReadString('\n')
		if err == io.EOF {
			return got
		}
		n, _ := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "Content-Length:")))
		_, _ = r.ReadString('\n')
		body := make([]byte, n)
		if _, err := io.ReadFull(r, body); err != nil {
			t.Fatal(err)
		}
		var resp struct {
			ID     int             `json:"id"`
			Result json.RawMessage `json:"result"`
		}
		if err := json.Unmarshal(body, &resp); err != nil {
			t.Fatal(err)
		}
		got[resp.ID] = resp.Result
	}
}

func TestFormattingAndRangeFormatting(t *testing.T) {
	src := "package p\n\nfunc a() {\nx:=1\n_ = x\n}\n\nfunc b() {\ny:=2\n_ = y\n}\n"
	uri := "file:///tmp/p/x.go"
	in := msg(1, "initialize", map[string]any{}) +
		msg(0, "textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "text": src}}) +
		msg(2, "textDocument/formatting", map[string]any{"textDocument": map[string]any{"uri": uri}}) +
		msg(3, "textDocument/rangeFormatting", map[string]any{"textDocument": map[string]any{"uri": uri},
			"range": map[string]any{"start": map[string]int{"line": 2}, "end": map[string]int{"line": 5}}}) +
		msg(4, "shutdown", nil) + msg(0, "exit", nil)
	var out bytes.Buffer
	gofmt := func(_ context.Context, _ string, b []byte) ([]byte, error) { return format.Source(b) }
	if err := lsp.Serve(context.Background(), strings.NewReader(in), &out, gofmt); err != nil {
		t.Fatal(err)
	}
	r := replies(t, out.Bytes())
	if !strings.Contains(string(r[1]), `"documentRangeFormattingProvider":true`) {
		t.Errorf("initialize: %s", r[1])
	}
	var whole, part []lsp.TextEdit
	if err := json.Unmarshal(r[2], &whole); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(r[3], &part); err != nil {
		t.Fatal(err)
	}
	if len(whole) != 4 || len(part) != 2 || part[0].Range.Start.Line != 3 || part[0].NewText != "\tx := 1\n" || part[1].NewText != "\t_ = x\n" {
		t.Errorf("whole %+v, range %+v", whole, part)
	}
}

func TestExitWithoutShutdown(t *testing.T) {
	err := lsp.Serve(context.Background(), strings.NewReader(msg(0, "exit", nil)), io.Discard, nil)
	if !errors.Is(err, lsp.ErrExitWithoutShutdown) {
		t.Fatalf("got %v", err)
	}
}

func TestOversizedContentLengthIsAnErrorNotAPanic(t *testing.T) {
	for _, n := range []string{"9000000000000000000", "2000000000"} {
		err := lsp.Serve(t.Context(), strings.NewReader("Content-Length: "+n+"\r\n\r\n"), io.Discard, nil)
		if err == nil || !strings.Contains(err.Error(), "limit") {
			t.Errorf("Content-Length %s: err = %v, want the size limit", n, err)
		}
	}
	err := lsp.Serve(t.Context(), strings.NewReader("Content-Length: 100\r\n\r\n{\"jsonrpc\""), io.Discard, nil)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("a message cut short: err = %v, want unexpected EOF", err)
	}
}
