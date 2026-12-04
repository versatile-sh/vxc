package load

import (
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
)

// IndexEntries is the number of directory summaries the index shards under dir hold.
func IndexEntries(dir string) int {
	total := 0
	for _, p := range IndexFiles(dir) {
		total += len(readIndexFile(p))
	}
	return total
}

// IndexFiles returns the paths of the index shard files under dir, sorted.
func IndexFiles(dir string) []string {
	var out []string
	_ = filepath.WalkDir(filepath.Join(dir, indexDir), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		out = append(out, p)
		return nil
	})
	slices.Sort(out)
	return out
}
