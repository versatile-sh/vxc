// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package printer

import (
	doccomment "go/doc/comment"
	"strings"
)

func formatDocComment(list commentGroup) commentGroup {
	var kind, text string
	var directives commentGroup
	if len(list) == 1 && strings.HasPrefix(list[0].text, "/*") {
		kind = "/*"
		text = list[0].text
		if !strings.Contains(text, "\n") || allStars(text) {
			return list
		}
		text = text[2 : len(text)-2]
	} else if strings.HasPrefix(list[0].text, "//") {
		kind = "//"
		var b strings.Builder
		for _, c := range list {
			after, found := strings.CutPrefix(c.text, "//")
			if !found {
				return list
			}
			if isDirective(after) {
				directives = append(directives, c)
				continue
			}
			b.WriteString(strings.TrimPrefix(after, " "))
			b.WriteString("\n")
		}
		text = b.String()
	} else {
		return list
	}

	if text == "" {
		return list
	}

	var p doccomment.Parser
	d := p.Parse(text)

	var pr doccomment.Printer
	text = string(pr.Comment(d))

	slash := list[0].slash
	if kind == "/*" {
		return commentGroup{{slash: slash, text: "/*\n" + text + "*/"}}
	}

	var out commentGroup
	for text != "" {
		var line string
		line, text, _ = strings.Cut(text, "\n")
		if line == "" {
			line = "//"
		} else if strings.HasPrefix(line, "\t") {
			line = "//" + line
		} else {
			line = "// " + line
		}
		out = append(out, comment{slash: slash, text: line})
	}
	if len(directives) > 0 {
		out = append(out, comment{slash: slash, text: "//"})
		for _, c := range directives {
			out = append(out, comment{slash: slash, text: c.text})
		}
	}
	return out
}

func isDirective(c string) bool {
	if strings.HasPrefix(c, "line ") || strings.HasPrefix(c, "extern ") || strings.HasPrefix(c, "export ") {
		return true
	}

	colon := strings.Index(c, ":")
	if colon <= 0 || colon+1 >= len(c) {
		return false
	}
	for i := 0; i <= colon+1; i++ {
		if i == colon {
			continue
		}
		b := c[i]
		if !('a' <= b && b <= 'z' || '0' <= b && b <= '9') {
			return false
		}
	}
	return true
}

func allStars(text string) bool {
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			j := i + 1
			for j < len(text) && (text[j] == ' ' || text[j] == '\t') {
				j++
			}
			if j < len(text) && text[j] != '*' {
				return false
			}
		}
	}
	return true
}
