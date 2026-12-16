package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/config"
	"vxc.versatile.sh/cmd/vxc/agentskill"
)

const (
	pointerBegin = "<!-- vxc-agent:begin -->"
	pointerEnd   = "<!-- vxc-agent:end -->"
)

var instructionFiles = []string{"AGENTS.md", "CLAUDE.md", "GEMINI.md", ".github/copilot-instructions.md", ".cursor/rules/vxc.mdc"}

func pointerText(skillDirs []string) string {
	where := "the `vx-setup` skill"
	if len(skillDirs) > 0 {
		quoted := make([]string, len(skillDirs))
		for i, d := range skillDirs {
			quoted[i] = "`" + d + "/" + agentskill.Name + "`"
		}
		where += " (" + strings.Join(quoted, ", ") + ")"
	}
	return "Go lint, format and tests in this repository can run through vxc (`vxc lint`, `vxc fmt`, `vxc test`). " +
		"To set them up, change them or measure them, load " + where + "; " +
		"`vxc agent install` refreshes it to the installed vxc."
}

const cursorHeader = "---\ndescription: How Go lint, format and tests run here (vxc)\nalwaysApply: true\n---\n\n"

type pointerResult struct {
	file, action string
}

var errBrokenMarker = errors.New("has a vxc-agent begin marker with no end marker after it; fix it by hand")

func writePointers(root string, create, skillDirs []string, dryRun bool) ([]pointerResult, error) {
	var out []pointerResult
	var failed error
	for _, rel := range instructionFiles {
		path := filepath.Join(filepath.Clean(root), filepath.FromSlash(rel))
		data, err := os.ReadFile(filepath.Clean(path))
		switch {
		case errors.Is(err, fs.ErrNotExist) && !slices.Contains(create, rel):
			continue
		case errors.Is(err, fs.ErrNotExist):
			data = nil
			if rel == ".cursor/rules/vxc.mdc" {
				data = []byte(cursorHeader)
			}
		case err != nil:
			return out, err
		}
		next, err := withPointer(data, pointerText(skillDirs))
		if err != nil {
			out = append(out, pointerResult{rel, "kept: " + err.Error()})
			failed = fmt.Errorf("%s %w", rel, err)
			continue
		}
		if bytes.Equal(next, data) {
			out = append(out, pointerResult{rel, "unchanged"})
			continue
		}
		action := "updated"
		if data == nil || rel == ".cursor/rules/vxc.mdc" && string(data) == cursorHeader {
			action = "created"
		}
		out = append(out, pointerResult{rel, action})
		if dryRun {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			return out, err
		}
		if err := config.WriteFile(path, next); err != nil {
			return out, err
		}
	}
	return out, failed
}

func withPointer(data []byte, text string) ([]byte, error) {
	body := text
	text = string(data)
	eol := "\n"
	if strings.Contains(text, "\r\n") {
		eol = "\r\n"
	}
	block := pointerBegin + eol + body + eol + pointerEnd
	start := strings.Index(text, pointerBegin)
	if start < 0 {
		switch {
		case text == "":
			return []byte(block + eol), nil
		case strings.HasSuffix(text, eol+eol):
			return []byte(text + block + eol), nil
		case strings.HasSuffix(text, eol):
			return []byte(text + eol + block + eol), nil
		default:
			return []byte(text + eol + eol + block + eol), nil
		}
	}
	end := strings.Index(text[start:], pointerEnd)
	if end < 0 {
		return nil, errBrokenMarker
	}
	end += start + len(pointerEnd)
	return []byte(text[:start] + block + text[end:]), nil
}
