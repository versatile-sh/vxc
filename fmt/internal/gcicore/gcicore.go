// Package gcicore is the part of github.com/daixiang0/gci v0.14.0 (pkg/format and pkg/gci LoadFormat) that vxfmt runs,
// without the zap logger those packages import. Importing the logger links net/http, crypto/tls and the cgo resolver
// into every vxfmt binary, which makes the process dynamically linked and slower to start (issue #435). The logic is
// unchanged; only the debug log calls, which are off at the default level, are removed. The differential tests in
// fmt/format compare it with the upstream package.
//
// Adapted from gci, BSD 3-Clause License, Copyright (c) 2020, Xiang Dai.
package gcicore

import (
	"bytes"
	"errors"
	goFormat "go/format"

	"github.com/daixiang0/gci/pkg/config"
	"github.com/daixiang0/gci/pkg/parse"
	"github.com/daixiang0/gci/pkg/section"
	"github.com/daixiang0/gci/pkg/specificity"
	"github.com/daixiang0/gci/pkg/utils"
)

// Block is the byte span of one import in the source.
type Block struct {
	Start, End int
}

// Format assigns each import to its best matching section.
func Format(data []*parse.GciImports, cfg *config.Config) (map[string][]*Block, error) {
	result := make(map[string][]*Block, len(cfg.Sections))
	for _, d := range data {
		var bestSection section.Section
		var bestSectionSpecificity specificity.MatchSpecificity = specificity.MisMatch{}
		for _, section := range cfg.Sections {
			sectionSpecificity := section.MatchSpecificity(d)
			if sectionSpecificity.IsMoreSpecific(specificity.MisMatch{}) && sectionSpecificity.Equal(bestSectionSpecificity) {
				return nil, nil
			}
			if sectionSpecificity.IsMoreSpecific(bestSectionSpecificity) {
				bestSectionSpecificity = sectionSpecificity
				bestSection = section
			}
		}
		if bestSection == nil {
			return nil, section.NoMatchingSectionForImportError{Imports: d}
		}
		result[bestSection.String()] = append(result[bestSection.String()], &Block{d.Start, d.End})
	}
	return result, nil
}

// LoadFormat returns the source and its gci-formatted form.
func LoadFormat(in []byte, path string, cfg config.Config) (src, dist []byte, err error) {
	src = in
	if cfg.SkipGenerated && parse.IsGeneratedFileByComment(string(src)) {
		return src, src, nil
	}
	imports, headEnd, tailStart, cStart, cEnd, err := parse.ParseFile(src, path)
	if err != nil {
		if errors.Is(err, parse.NoImportError{}) {
			return src, src, nil
		}
		return nil, nil, err
	}
	if len(imports) <= 1 {
		return src, src, nil
	}
	result, err := Format(imports, &cfg)
	if err != nil {
		return nil, nil, err
	}
	firstWithIndex := true
	var body []byte
	for _, s := range cfg.Sections {
		if len(result[s.String()]) > 0 {
			if len(body) > 0 {
				body = append(body, utils.Linebreak)
			}
			for _, d := range result[s.String()] {
				if firstWithIndex {
					firstWithIndex = false
				} else {
					body = append(body, utils.Indent)
				}
				body = append(body, src[d.Start:d.End]...)
			}
		}
	}
	head := make([]byte, headEnd)
	copy(head, src[:headEnd])
	tail := make([]byte, len(src)-tailStart)
	copy(tail, src[tailStart:])
	if cStart != 0 {
		head = append(head, src[cStart:cEnd]...)
		head = append(head, utils.Linebreak)
	}
	head = append(head, `import (`...)
	head = append(head, utils.Linebreak)
	body = append(body, []byte{utils.RightParenthesis, utils.Linebreak}...)

	var totalLen int
	for _, s := range [][]byte{head, body, tail} {
		totalLen += len(s)
	}
	dist = make([]byte, totalLen)
	var i int
	for _, s := range [][]byte{head, body, tail} {
		i += copy(dist[i:], s)
	}
	dist = bytes.ReplaceAll(dist, []byte{utils.WinLinebreak}, []byte{utils.Linebreak})
	dist, err = goFormat.Source(dist)
	if err != nil {
		return nil, nil, err
	}
	return src, dist, nil
}
