//go:build parity && history

package paritytest

import (
	"bytes"
	"context"
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/golangci/revgrep"

	"github.com/versatile-sh/vxc/kit/diff"
)

func TestDiffMatchesRevgrepOnHistory(t *testing.T) {
	dir := corpusDir(t)
	commits := gitLines(t, dir, "rev-list", "--no-merges", "--min-parents=1", "--max-count", strconv.Itoa(parityCommits), "HEAD")
	if len(commits) == 0 {
		t.Fatal("the corpus has no commit with a parent: point VX_PARITY_DIR at a checkout with history, not a shallow clone")
	}
	checked, long := 0, 0
	for _, c := range commits {
		patch := git(t, dir, "diff", "--color=never", "--no-ext-diff", "--src-prefix=a/", "--dst-prefix=b/", c+"~", c, "--")
		ours, err := diff.Parse(bytes.NewReader(patch))
		if err != nil {
			t.Fatalf("%s: %v", c, err)
		}
		for _, whole := range []bool{false, true} {
			theirs := revgrep.Checker{Patch: bytes.NewReader(patch), WholeFiles: whole}
			if err := theirs.Prepare(context.Background()); err != nil {
				t.Fatalf("%s: revgrep: %v", c, err)
			}
			got := ours
			if whole {
				got = ours.Whole()
			}
			for file, lines := range ours {
				if hasLongLine(patch, file) {
					long++
					continue
				}
				last := 1
				if len(lines) > 0 {
					last = lines[len(lines)-1]
				}
				for line := 1; line <= last+2; line++ {
					_, want := theirs.IsNew(file, line)
					if got.Has(file, line) != want {
						t.Fatalf("%s %s:%d whole=%v: vxc %v, revgrep %v", c, file, line, whole, got.Has(file, line), want)
					}
					checked++
				}
			}
		}
	}
	t.Logf("%d commits, %d file lines: identical to revgrep, the filter of golangci-lint --new-from-rev and --new-from-patch; %d file diffs skipped for a line of %d bytes or more, which revgrep splits into pieces and misses (lint/DIVERGENCES.md, long-patch-line)", len(commits), checked, long, revgrepLine)
}

const revgrepLine = 4096

func hasLongLine(patch []byte, file string) bool {
	_, rest, ok := bytes.Cut(patch, []byte("\n+++ b/"+file+"\n"))
	if !ok {
		return false
	}
	if next := bytes.Index(rest, []byte("\ndiff --git ")); next >= 0 {
		rest = rest[:next]
	}
	for line := range bytes.SplitSeq(rest, []byte("\n")) {
		if len(line) >= revgrepLine {
			return true
		}
	}
	return false
}

const parityCommits = 100

func git(t *testing.T, dir string, args ...string) []byte {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return out
}

func gitLines(t *testing.T, dir string, args ...string) []string {
	t.Helper()
	return strings.Fields(string(git(t, dir, args...)))
}
