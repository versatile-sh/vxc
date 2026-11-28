package format_test

import (
	"bytes"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	gofumpt "mvdan.cc/gofumpt/format"

	"github.com/versatile-sh/vxc/fmt/format"
)

type ruleStat struct{ fires, changed, unchanged int }

func TestFumptRulesAgreeWithGofumpt(t *testing.T) {
	inputs := map[string][]byte{}
	for i, src := range gofumptScripts(t) {
		inputs["gofumpt script "+strconv.Itoa(i)] = src
	}
	for _, tc := range fumptCases {
		inputs["case "+tc.name] = []byte(tc.src)
	}
	inputs["seed messy"] = []byte(messySeed)
	inputs["seed unstable"] = []byte(unstableFumpt)
	if root := os.Getenv("VX_CHECK_CORPUS"); root != "" && !testing.Short() {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
				return err
			}
			src, err := os.ReadFile(path)
			if err == nil {
				inputs[path] = src
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	var c format.Checker
	stats := map[string]*ruleStat{}
	for _, name := range slices.Sorted(maps.Keys(inputs)) {
		src := inputs[name]
		want, err := gofumpt.Source(src, fumptOpts)
		if err != nil {
			continue
		}
		changed := !bytes.Equal(want, src)
		for _, strict := range []bool{true, false} {
			for _, rule := range c.FiringRules(src, fumptOpts, strict) {
				st := stats[rule]
				if st == nil {
					st = new(ruleStat)
					stats[rule] = st
				}
				st.fires++
				if changed {
					st.changed++
				} else {
					st.unchanged++
				}
				if strict && !changed {
					t.Errorf("%s: strict rule %q fires but gofumpt leaves the file unchanged", name, rule)
				}
			}
		}
	}
	for _, rule := range slices.Sorted(maps.Keys(stats)) {
		st := stats[rule]
		t.Logf("rule %-20s fires=%d changed=%d unchanged=%d", rule, st.fires, st.changed, st.unchanged)
	}
}
