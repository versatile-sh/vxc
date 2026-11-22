// Package diff says which lines a change touched, from a unified patch or from git, with the semantics of
// golangci-lint's new-issue filter (golangci/revgrep): a line the patch adds is new, an untracked file is new as a whole.
package diff

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Changes maps a slash-separated path, relative to the directory git ran in, to its added lines in ascending order;
// a nil slice means every line of the file is new.
type Changes map[string][]int

// Has reports whether line of file is new; file is relative to the directory git ran in.
func (c Changes) Has(file string, line int) bool {
	lines, ok := c[filepath.ToSlash(file)]
	if !ok {
		return false
	}
	if lines == nil {
		return true
	}
	_, found := slices.BinarySearch(lines, line)
	return found
}

// Whole returns the changes with every touched file new as a whole, as golangci-lint's whole-files option does.
func (c Changes) Whole() Changes {
	out := make(Changes, len(c))
	for file := range c {
		out[file] = nil
	}
	return out
}

// Dirs returns the slash-separated directories that hold a touched file, so a run can skip every other directory.
func (c Changes) Dirs() map[string]bool {
	dirs := make(map[string]bool, len(c))
	for file := range c {
		dirs[path.Dir(file)] = true
	}
	return dirs
}

// Parse reads a unified patch and records the lines each file gains; a file whose new side is /dev/null gains none.
func Parse(patch io.Reader) (Changes, error) {
	changes := Changes{}
	var file string
	var line int
	sc := bufio.NewScanner(patch)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		text := sc.Text()
		line++
		switch {
		case strings.HasPrefix(text, "+++ "):
			file = newPath(text[4:])
			if file != "" {
				changes[file] = []int{}
			}
		case strings.HasPrefix(text, "@@ "):
			start, err := hunkStart(text)
			if err != nil {
				return nil, err
			}
			line = start - 1
		case strings.HasPrefix(text, "-"):
			line--
		case strings.HasPrefix(text, "+") && file != "":
			changes[file] = append(changes[file], line)
		}
	}
	return changes, sc.Err()
}

func newPath(name string) string {
	name, _, _ = strings.Cut(name, "\t")
	if name == "/dev/null" {
		return ""
	}
	if unquoted, err := strconv.Unquote(name); err == nil {
		name = unquoted
	}
	_, rest, found := strings.Cut(name, "/")
	if !found {
		return name
	}
	return rest
}

func hunkStart(header string) (int, error) {
	fields := strings.Fields(header)
	if len(fields) < 3 || !strings.HasPrefix(fields[2], "+") {
		return 0, fmt.Errorf("malformed hunk header %q", header)
	}
	start, _, _ := strings.Cut(fields[2][1:], ",")
	n, err := strconv.Atoi(start)
	if err != nil {
		return 0, fmt.Errorf("malformed hunk header %q: %w", header, err)
	}
	return n, nil
}

// Request names the base, as golangci-lint's flags do: Rev (new-from-rev), MergeBase (new-from-merge-base, its merge
// base with HEAD) or neither (new: the unstaged and untracked changes, or else the last commit).
type Request struct {
	Rev       string
	MergeBase string
}

// Git runs git in dir and returns the lines the request's change touched; untracked files count as new unless the
// request falls back to HEAD~. ErrNoRepo means dir is not in a git work tree.
func Git(ctx context.Context, dir string, req Request) (Changes, error) {
	if err := gitCmd(ctx, dir, "rev-parse", "--is-inside-work-tree").Run(); err != nil {
		return nil, ErrNoRepo
	}
	untracked, err := output(ctx, dir, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	from := req.Rev
	if from != "" {
		full, err := output(ctx, dir, "rev-parse", "--verify", "--quiet", from+"^{commit}")
		if err != nil {
			return nil, fmt.Errorf("unknown revision %s: %w", from, err)
		}
		from = strings.TrimSpace(string(full))
	}
	if req.MergeBase != "" {
		base, err := output(ctx, dir, "merge-base", req.MergeBase, "HEAD")
		if err != nil {
			return nil, err
		}
		from = strings.TrimSpace(string(base))
	}
	if from == "" {
		patch, err := gitDiff(ctx, dir)
		if err != nil {
			return nil, err
		}
		if len(patch) == 0 && len(bytes.TrimSpace(untracked)) == 0 {
			return parseDiff(ctx, dir, nil, "HEAD~")
		}
		return parseDiff(ctx, dir, untracked)
	}
	return parseDiff(ctx, dir, untracked, from)
}

// ErrNoRepo is returned by Git outside a git work tree.
var ErrNoRepo = errors.New("not in a git work tree; a new-code filter needs git or a patch file")

func parseDiff(ctx context.Context, dir string, untracked []byte, from ...string) (Changes, error) {
	patch, err := gitDiff(ctx, dir, from...)
	if err != nil {
		return nil, err
	}
	changes, err := Parse(bytes.NewReader(patch))
	if err != nil {
		return nil, err
	}
	for name := range strings.SplitSeq(string(untracked), "\x00") {
		if name != "" && !strings.HasSuffix(name, "/") {
			changes[name] = nil
		}
	}
	return changes, nil
}

func gitDiff(ctx context.Context, dir string, from ...string) ([]byte, error) {
	args := append([]string{"diff", "--color=never", "--no-ext-diff", "--src-prefix=a/", "--dst-prefix=b/", "--relative"}, from...)
	return output(ctx, dir, append(args, "--")...)
}

func output(ctx context.Context, dir string, args ...string) ([]byte, error) {
	cmd := gitCmd(ctx, dir, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

func gitCmd(ctx context.Context, dir string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-c", "core.quotepath=off"}, args...)...)
	cmd.Dir = dir
	return cmd
}
