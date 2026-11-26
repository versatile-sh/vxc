package load

import "path/filepath"

// IndexEntries is the number of directory summaries the index file under dir holds.
func IndexEntries(dir string) int { return len(readIndexFile(filepath.Join(dir, "load-index-v1"))) }

// IndexFile is the path of the index file under dir.
func IndexFile(dir string) string { return filepath.Join(dir, "load-index-v1") }
