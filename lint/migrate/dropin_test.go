package migrate

import (
	"slices"
	"strings"
	"testing"
)

func TestDropInIgnoresStaticcheckConfAndTakesItsSettingsFromTheGolangciConfig(t *testing.T) {
	dir := "testdata/staticcheck-dropin"
	res, ok, err := Golangci(dir, dir)
	if err != nil || !ok {
		t.Fatalf("Golangci: ok=%v err=%v", ok, err)
	}
	if len(res.Sources) != 1 {
		t.Errorf("sources = %v, want only the golangci-lint config", res.Sources)
	}
	if u := res.Uncovered(); len(u) != 0 {
		t.Errorf("uncovered = %v", u)
	}
	for _, want := range []string{"typed-options:\n  staticcheck:\n    initialisms:\n      - API", "  - SA4006\n", "  - ST1005\n", "  - ST1000\n"} {
		if !strings.Contains(res.Config, want) {
			t.Errorf("config lacks %q:\n%s", want, res.Config)
		}
	}
	if strings.Contains(res.Config, "  - S1000\n") {
		t.Errorf("S1000 survived -S*")
	}
}

func TestACategoryGlobMatchesOnlyItsOwnCategory(t *testing.T) {
	for _, tc := range []struct {
		c, n string
		want bool
	}{
		{"S*", "S1000", true},
		{"S*", "SA1000", false},
		{"S*", "ST1000", false},
		{"SA*", "SA4006", true},
		{"S1*", "S1000", true},
		{"SA4*", "SA1000", false},
		{"all", "ST1000", true},
		{"ST1003", "ST1003", true},
	} {
		if got := matchCheck(tc.c, tc.n); got != tc.want {
			t.Errorf("matchCheck(%q, %q) = %v", tc.c, tc.n, got)
		}
	}
	if slices.Contains(staticcheckChecks([]string{"all", "-S*"}, ""), "S1000") {
		t.Error("S1000 survived -S*")
	}
}

func TestEveryHostedLinterSettingIsMigrated(t *testing.T) {
	dir := "testdata/hosted-settings"
	res, ok, err := Golangci(dir, dir)
	if err != nil || !ok {
		t.Fatalf("Golangci: ok=%v err=%v", ok, err)
	}
	if u := res.Uncovered(); len(u) != 0 {
		t.Errorf("uncovered = %v", u)
	}
	for _, want := range []string{"    check-escaping-errors: true", "      - API", "      - strings"} {
		if !strings.Contains(res.Config, want) {
			t.Errorf("config lacks %q:\n%s", want, res.Config)
		}
	}
}

func TestEveryExhaustiveSettingMigratesIntoTypedOptions(t *testing.T) {
	dir := "testdata/exhaustive"
	res, ok, err := Golangci(dir, dir)
	if err != nil || !ok {
		t.Fatalf("Golangci: ok=%v err=%v", ok, err)
	}
	if u := res.Uncovered(); len(u) != 0 {
		t.Errorf("uncovered = %v", u)
	}
	for _, key := range []string{
		"check", "default-signifies-exhaustive", "default-case-required", "package-scope-only", "explicit-exhaustive",
		"ignore-constants", "ignore-types", "only-types", "explicit-exhaustive-switch", "explicit-exhaustive-map",
		"ignore-enum-members", "ignore-enum-types",
	} {
		if !strings.Contains(res.Config, "    "+key+":") {
			t.Errorf("typed-options exhaustive lacks %q:\n%s", key, res.Config)
		}
	}
}
