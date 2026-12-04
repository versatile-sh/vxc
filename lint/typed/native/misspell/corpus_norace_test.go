//go:build !race

package misspell

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestCorpusIsReportedAsUpstreamDoes(t *testing.T) {
	roots := corpusRoots(t)
	var files []string
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return err
			case d.IsDir() && (d.Name() == ".git" || d.Name() == "node_modules"):
				return filepath.SkipDir
			case d.Type().IsRegular() && slices.Contains([]string{".go", ".md", ".mdx", ".txt", ".yml"}, filepath.Ext(path)):
				files = append(files, path)
			}
			return nil
		})
	}
	if len(files) < 100 {
		t.Fatalf("only %d files under %v", len(files), roots)
	}
	compared, reported := 0, 0
	for _, s := range settings {
		for _, path := range files {
			b, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			src := string(b)
			got, want := nativeDiffs(t, s, src), hostedDiffs(s, src)
			if !slices.Equal(got, want) {
				t.Errorf("%+v on %s: native reports %d, hosted %d, first difference %s", s, path, len(got), len(want), firstDifference(got, want))
			}
			compared++
			reported += len(want)
		}
	}
	t.Logf("%d (file, settings) pairs compared, %d misspellings in the hosted output", compared, reported)
	if reported == 0 {
		t.Error("the hosted analyzer reported nothing on the corpus, so nothing was compared")
	}
}
