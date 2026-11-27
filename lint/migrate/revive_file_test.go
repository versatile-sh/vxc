package migrate

import (
	"path/filepath"
	"strings"
	"testing"

	revivehost "github.com/versatile-sh/vxc/lint/host/revive"
)

func reviveFile(t *testing.T, path string) (*Result, error) {
	t.Helper()
	s, err := revivehost.SettingsFromFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return ReviveFile(path, s)
}

func TestReviveFileRunsTheHostedReviveWithItsSettings(t *testing.T) {
	res, err := reviveFile(t, filepath.Join("testdata", "revive", "revive.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Config, "typed-options:") || !strings.Contains(res.Config, "revive") {
		t.Fatalf("the config does not carry the revive settings:\n%s", res.Config)
	}
	if strings.Contains(res.Config, "doc-comment: warn") {
		t.Fatalf("the revive file still maps to doc-comment:\n%s", res.Config)
	}
}

func TestReviveFileRejectsABrokenFile(t *testing.T) {
	if _, err := revivehost.SettingsFromFile(filepath.Join("testdata", "bad-revive", "revive.toml")); err == nil {
		t.Fatal("a broken revive.toml was accepted")
	}
}
