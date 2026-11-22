package peers

import (
	"os"
	"strings"
	"testing"
)

func TestLoadParsesEveryPin(t *testing.T) {
	p, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"go", "golangci-lint", "gofumpt", "goimports", "gci", "golines", "revive", "staticcheck", "forbidigo", "gotestsum", "vlint"} {
		if p.Peers[n] == "" {
			t.Errorf("no pin for %s", n)
		}
	}
	if p.Embedded["gci"] == "" || p.Embedded["goimports"] == "" {
		t.Error("the embedded versions of gci and goimports are not recorded")
	}
}

func TestMiseInstallsThePins(t *testing.T) {
	p, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../../mise.toml")
	if err != nil {
		t.Fatal(err)
	}
	mise := string(data)
	for name, line := range map[string]string{
		"go": "go = ", "golangci-lint": "golangci-lint = ", "gofumpt": "mvdan.cc/gofumpt", "goimports": "x/tools/cmd/goimports",
		"gci": "daixiang0/gci", "golines": "golangci/golines", "revive": "mgechev/revive", "staticcheck": "honnef.co/go/tools/cmd/staticcheck",
		"forbidigo": "forbidigo", "gotestsum": "gotestsum", "vlint": "go-lint/cmd/vlint",
	} {
		var entry string
		for _, l := range strings.Split(mise, "\n") {
			if strings.Contains(l, line) && strings.Contains(l, "=") && !strings.HasPrefix(l, "[") {
				entry = l
				break
			}
		}
		if entry == "" {
			t.Errorf("mise.toml does not install %s", name)
			continue
		}
		if !strings.Contains(entry, `"`+strings.TrimPrefix(p.Peers[name], "v")+`"`) {
			t.Errorf("mise.toml pins %s as %s, peers.toml as %s", name, entry, p.Peers[name])
		}
	}
}

func TestSameIgnoresTheLeadingV(t *testing.T) {
	if !same("v0.12.0", "0.12.0") || same("v0.12.0", "v0.12.1") {
		t.Error("same compares versions wrongly")
	}
}

func TestStampIsSorted(t *testing.T) {
	p := Pins{Peers: map[string]string{"b": "2", "a": "1"}}
	if got := p.Stamp(); got != "a=1 b=2" {
		t.Errorf("Stamp = %q", got)
	}
}
