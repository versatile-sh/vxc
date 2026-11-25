package app

import (
	"fmt"
	"go/token"
	"io"
	"os"
	"path/filepath"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/rules"
	"github.com/versatile-sh/vxc/lint/rules/adrref"
)

const protoExt = ".proto"

func protoWanted(chosen []port.SyntaxRule) string {
	for _, r := range chosen {
		if r.Name() == adrref.Name {
			return protoExt
		}
	}
	return ""
}

func protoFindings(cfg *rules.Config, paths []string, errOut io.Writer) []port.Finding {
	var out []port.Finding
	for _, p := range paths {
		src, err := os.ReadFile(filepath.Clean(p))
		if err != nil {
			fmt.Fprintln(errOut, err)
			continue
		}
		var found []port.Finding
		for _, at := range adrref.ProtoComments(src) {
			found = append(found, port.Finding{Pos: token.Position{Filename: p, Line: at.Line, Column: at.Col}, Rule: adrref.Name, Message: adrref.Message})
		}
		out = append(out, levelled(cfg, cfg.Rel(p), found)...)
	}
	return out
}
