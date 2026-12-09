package coverage_test

import (
	"bytes"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/coverage"
	"github.com/versatile-sh/vxc/lint/rules"
	"github.com/versatile-sh/vxc/lint/typed/full"
)

var update = flag.Bool("update", false, "rewrite docs/linters-coverage.md and checks.json")

func TestDocIsCurrent(t *testing.T) {
	inv, err := coverage.Load()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join("..", "..", "docs", "linters-coverage.md")
	want := coverage.Render(inv)
	if *update {
		if err := os.WriteFile(path, []byte(want), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatal("docs/linters-coverage.md is stale: go test ./lint/coverage -update")
	}
}

func TestStatusMatchesCode(t *testing.T) {
	inv, err := coverage.Load()
	if err != nil {
		t.Fatal(err)
	}
	native := append(rules.Names(), "nolint-unused")
	for _, l := range inv.Linters {
		if !slices.Contains([]coverage.Status{coverage.Native, coverage.Hosted, coverage.Partial, coverage.Vxfmt, coverage.Missing}, l.Status) {
			t.Errorf("%s: unknown status %q", l.Name, l.Status)
		}
		if (l.Status == coverage.Missing) != (l.Vxlint == "") {
			t.Errorf("%s: status %s with vxlint %q", l.Name, l.Status, l.Vxlint)
		}
		for _, id := range strings.Split(l.Vxlint, ", ") {
			switch {
			case id == "" || l.Status == coverage.Vxfmt:
			case strings.HasPrefix(id, "typed "):
				n := strings.TrimPrefix(id, "typed ")
				if _, ok := full.Registry[n]; !ok && full.Groups()[n] == nil {
					t.Errorf("%s: typed analyzer or group %q is not registered", l.Name, n)
				}
			case !slices.Contains(native, id):
				t.Errorf("%s: rule %q is not a vxlint rule", l.Name, id)
			}
		}
		if l.Status == coverage.Hosted && !strings.HasPrefix(l.Vxlint, "typed ") {
			t.Errorf("%s: hosted but runs no typed analyzer", l.Name)
		}
	}
}

var peerLine = regexp.MustCompile(`^(\S+)(?: \[deprecated\])?: .*\[([^\]]*)\]\s*$`)

func TestFastSetIsTheOneOfThePinnedPeer(t *testing.T) {
	inv, err := coverage.Load()
	if err != nil {
		t.Fatal(err)
	}
	var have []string
	for _, l := range inv.Linters {
		if l.Kind == "linter" && l.Fast {
			have = append(have, l.Name)
		}
	}
	if len(have) == 0 {
		t.Fatal("no linter is marked fast in golangci.json")
	}
	bin, err := exec.LookPath("golangci-lint")
	if err != nil || testing.Short() {
		t.Skip("golangci-lint is not installed")
	}
	var version bytes.Buffer
	cmd := exec.Command(bin, "--version")
	cmd.Stdout = &version
	if err := cmd.Run(); err != nil || !strings.Contains(version.String(), strings.TrimPrefix(inv.Peer, "golangci-lint ")) {
		if os.Getenv("VX_SKIP_PEER_VERSION") != "" {
			t.Skipf("the golangci-lint on PATH is not %s", inv.Peer)
		}
		t.Fatalf("the golangci-lint on PATH is not %s: run through mise, or set VX_SKIP_PEER_VERSION=1", inv.Peer)
	}
	out, err := exec.Command(bin, "linters", "--no-config", "--default", "all").Output()
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, line := range strings.Split(string(out), "\n") {
		if m := peerLine.FindStringSubmatch(line); m != nil && slices.Contains(strings.Split(strings.ReplaceAll(m[2], " ", ""), ","), "fast") {
			want = append(want, m[1])
		}
	}
	slices.Sort(have)
	slices.Sort(want)
	if !slices.Equal(have, want) {
		t.Fatalf("golangci.json marks fast %v, %s reports %v", have, inv.Peer, want)
	}
}
