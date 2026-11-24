// Package lsp is vxfmt's language server: whole-document and range formatting over JSON-RPC on standard input and
// output, with full-text document sync and no other feature.
package lsp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/fmt/edit"
)

const maxMessage = 1 << 30

// Formatter formats src, the content of the file at filename.
type Formatter func(ctx context.Context, filename string, src []byte) ([]byte, error)

type request struct {
	ID     *json.RawMessage `json:"id,omitempty"`
	Method string           `json:"method"`
	Params json.RawMessage  `json:"params,omitempty"`
}

type response struct {
	JSONRPC string           `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id"`
	Result  any              `json:"result"`
	Error   *rpcError        `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Position is an LSP position; vxfmt edits whole lines, so Character is always 0.
type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

// Range is an LSP range.
type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

// TextEdit is an LSP text edit.
type TextEdit struct {
	Range   Range  `json:"range"`
	NewText string `json:"newText"`
}

type docParams struct {
	TextDocument struct {
		URI  string `json:"uri"`
		Text string `json:"text"`
	} `json:"textDocument"`
	ContentChanges []struct {
		Text string `json:"text"`
	} `json:"contentChanges"`
	Range *Range `json:"range"`
}

// Server holds the open documents.
type Server struct {
	format Formatter
	mu     sync.Mutex
	docs   map[string][]byte
	down   bool
}

// ErrExitWithoutShutdown is returned when the client sends exit before shutdown, so the process exits 1 as LSP says.
var ErrExitWithoutShutdown = errors.New("exit without shutdown")

// Serve answers requests from in on out until the client sends exit.
func Serve(ctx context.Context, in io.Reader, out io.Writer, format Formatter) error {
	s := &Server{format: format, docs: map[string][]byte{}}
	r := bufio.NewReader(in)
	for {
		body, err := readMessage(r)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		var req request
		if err := json.Unmarshal(body, &req); err != nil {
			return fmt.Errorf("lsp: bad message: %w", err)
		}
		if req.Method == "exit" {
			if s.down {
				return nil
			}
			return ErrExitWithoutShutdown
		}
		result, rerr := s.handle(ctx, req)
		if req.ID == nil {
			continue
		}
		if err := writeMessage(out, response{JSONRPC: "2.0", ID: req.ID, Result: result, Error: rerr}); err != nil {
			return err
		}
	}
}

func (s *Server) handle(ctx context.Context, req request) (any, *rpcError) {
	switch req.Method {
	case "initialize":
		return map[string]any{
			"capabilities": map[string]any{
				"textDocumentSync":                1,
				"documentFormattingProvider":      true,
				"documentRangeFormattingProvider": true,
			},
			"serverInfo": map[string]string{"name": "vxfmt"},
		}, nil
	case "shutdown":
		s.down = true
		return nil, nil
	case "textDocument/didOpen", "textDocument/didChange", "textDocument/didClose":
		s.sync(req)
		return nil, nil
	case "textDocument/formatting", "textDocument/rangeFormatting":
		return s.formatting(ctx, req)
	}
	if req.ID != nil && !strings.HasPrefix(req.Method, "$/") {
		return nil, &rpcError{Code: -32601, Message: "method not found: " + req.Method}
	}
	return nil, nil
}

func (s *Server) sync(req request) {
	var p docParams
	if json.Unmarshal(req.Params, &p) != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch req.Method {
	case "textDocument/didOpen":
		s.docs[p.TextDocument.URI] = []byte(p.TextDocument.Text)
	case "textDocument/didChange":
		if n := len(p.ContentChanges); n > 0 {
			s.docs[p.TextDocument.URI] = []byte(p.ContentChanges[n-1].Text)
		}
	case "textDocument/didClose":
		delete(s.docs, p.TextDocument.URI)
	}
}

func (s *Server) formatting(ctx context.Context, req request) (any, *rpcError) {
	var p docParams
	if err := json.Unmarshal(req.Params, &p); err != nil {
		return nil, &rpcError{Code: -32602, Message: err.Error()}
	}
	s.mu.Lock()
	src, ok := s.docs[p.TextDocument.URI]
	s.mu.Unlock()
	if !ok {
		return nil, &rpcError{Code: -32602, Message: "document not open: " + p.TextDocument.URI}
	}
	out, err := s.format(ctx, filename(p.TextDocument.URI), src)
	if err != nil {
		return nil, &rpcError{Code: -32603, Message: err.Error()}
	}
	edits := edit.Lines(src, out)
	if p.Range != nil {
		end := p.Range.End.Line
		if p.Range.End.Character == 0 && end > p.Range.Start.Line {
			end--
		}
		edits = edit.Within(edits, p.Range.Start.Line, end)
	}
	return TextEdits(src, edits), nil
}

// TextEdits converts line edits of src into LSP text edits; an edit that reaches an unterminated last line ends at
// that line's end, in UTF-16 code units as LSP counts them.
func TextEdits(src []byte, edits []edit.Edit) []TextEdit {
	lines := strings.SplitAfter(string(src), "\n")
	out := make([]TextEdit, 0, len(edits))
	for _, e := range edits {
		end := Position{Line: e.End}
		if e.End >= len(lines) || e.End == len(lines)-1 && lines[e.End] == "" {
			last := len(lines) - 1
			if lines[last] == "" {
				end = Position{Line: last}
			} else {
				end = Position{Line: last, Character: utf16Len(lines[last])}
			}
		}
		out = append(out, TextEdit{Range: Range{Start: Position{Line: e.Start}, End: end}, NewText: string(e.New)})
	}
	return out
}

func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		if r >= 0x10000 {
			n += 2
		} else {
			n++
		}
	}
	return n
}

func filename(uri string) string {
	if u, err := url.Parse(uri); err == nil && u.Scheme == "file" {
		return u.Path
	}
	return uri
}

func readMessage(r *bufio.Reader) ([]byte, error) {
	length := -1
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		if v, ok := strings.CutPrefix(line, "Content-Length:"); ok {
			if length, err = strconv.Atoi(strings.TrimSpace(v)); err != nil {
				return nil, fmt.Errorf("lsp: bad Content-Length: %w", err)
			}
		}
	}
	if length < 0 {
		return nil, errors.New("lsp: message without Content-Length")
	}
	if length > maxMessage {
		return nil, fmt.Errorf("lsp: message of %d bytes exceeds the %d byte limit", length, maxMessage)
	}
	var body bytes.Buffer
	body.Grow(min(length, 1<<20))
	n, err := io.CopyN(&body, r, int64(length))
	if err != nil && n > 0 && errors.Is(err, io.EOF) {
		err = io.ErrUnexpectedEOF
	}
	return body.Bytes(), err
}

func writeMessage(w io.Writer, v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "Content-Length: %d\r\n\r\n%s", len(body), body)
	return err
}
