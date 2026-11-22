package corpus

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

func readJSONL[T any](path string) ([]T, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []T
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		var v T
		if json.Unmarshal(sc.Bytes(), &v) == nil {
			out = append(out, v)
		}
	}
	return out, sc.Err()
}

type cell struct {
	modules, files, equal, divergent, crashes int
	pass, diff, crash, timeout, skip          int
	divergentModules                          []string
}

// Report writes the corpus summary as Markdown: the composition of the manifest and the matrix of tool by peer.
func Report(manifest, results string, w io.Writer) error {
	entries, err := readJSONL[Entry](manifest)
	if err != nil {
		return err
	}
	rows, err := readJSONL[Result](results)
	if err != nil {
		return err
	}
	byKey := map[string]Entry{}
	for _, e := range entries {
		byKey[e.Key()] = e
	}
	done := map[string]bool{}
	cells := map[[2]string]*cell{}
	for _, r := range rows {
		done[r.Module+"@"+r.Version] = true
		k := [2]string{r.Tool, r.Peer}
		c := cells[k]
		if c == nil {
			c = &cell{}
			cells[k] = c
		}
		switch r.Status {
		case Pass:
			c.pass++
		case Diff:
			c.diff++
			c.divergentModules = append(c.divergentModules, r.Module+"@"+r.Version)
		case Crash:
			c.crash++
			c.divergentModules = append(c.divergentModules, r.Module+"@"+r.Version+" (crash)")
		case Timeout:
			c.timeout++
		case Skip:
			c.skip++
		}
		if r.Status != Skip {
			c.modules++
			c.files += r.Files
			c.equal += r.Equal
			c.divergent += r.Divergent
			c.crashes += r.Crashes
		}
	}
	var size int64
	why := map[string]int{}
	goDir := map[string]int{}
	for k := range done {
		e := byKey[k]
		size += e.ZipBytes
		why[strings.SplitN(e.Why, ":", 2)[0]]++
		goDir[minor(e.Go)]++
	}
	fmt.Fprintf(w, "Manifest: %d modules selected, %d run (%.1f GB of zips).\n\n", len(entries), len(done), float64(size)/1e9)
	fmt.Fprintf(w, "Why chosen (run modules): %s.\n\n", counts(why))
	fmt.Fprintf(w, "go directive (run modules): %s.\n\n", counts(goDir))
	fmt.Fprintln(w, "| Tool | Peer | Modules | Files or items | Equal | Divergent | Crashes | Pass | Diff | Crash | Timeout | Skip |")
	fmt.Fprintln(w, "|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|")
	var keys [][2]string
	for k := range cells {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i][0] != keys[j][0] {
			return keys[i][0] < keys[j][0]
		}
		return keys[i][1] < keys[j][1]
	})
	for _, k := range keys {
		c := cells[k]
		fmt.Fprintf(w, "| %s | %s | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d |\n", k[0], k[1], c.modules, c.files, c.equal, c.divergent, c.crashes, c.pass, c.diff, c.crash, c.timeout, c.skip)
	}
	fmt.Fprintln(w)
	for _, k := range keys {
		c := cells[k]
		if len(c.divergentModules) == 0 {
			continue
		}
		list := c.divergentModules
		more := ""
		if len(list) > 25 {
			list, more = list[:25], fmt.Sprintf(", and %d more in results.jsonl", len(c.divergentModules)-25)
		}
		fmt.Fprintf(w, "- %s vs %s, modules that differ: %s%s\n", k[0], k[1], strings.Join(list, ", "), more)
	}
	return nil
}

func counts(m map[string]int) string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s %d", k, m[k]))
	}
	return strings.Join(parts, ", ")
}
