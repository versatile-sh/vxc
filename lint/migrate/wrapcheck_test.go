package migrate

import (
	"slices"
	"testing"
)

const wrapcheckOnly = "version: \"2\"\nlinters:\n  default: none\n  enable: [wrapcheck]\n"

func TestWrapcheckIsNotDelegated(t *testing.T) {
	cases := map[string]string{
		"bare":                 wrapcheckOnly,
		"settings":             wrapcheckOnly + "  settings:\n    wrapcheck:\n      ignore-sigs: [\".Errorf(\"]\n      extra-ignore-sigs: [\".Wrap(\"]\n      ignore-sig-regexps: [\"\\\\.New.*Error\\\\(\"]\n      ignore-package-globs: [\"encoding/*\"]\n      ignore-interface-regexps: [\"^(?i)c\\\\w+er$\"]\n      report-internal-errors: true\n",
		"number for a list":    wrapcheckOnly + "  settings:\n    wrapcheck:\n      ignore-sigs: 5\n",
		"null and comma lists": wrapcheckOnly + "  settings:\n    wrapcheck:\n      ignore-sigs: [null, \".Wrap(\"]\n      extra-ignore-sigs: \".Wrap(,.Wrapf(\"\n",
	}
	for name, golangci := range cases {
		t.Run(name, func(t *testing.T) {
			res, _ := migrated(t, golangci)
			if slices.Contains(res.Delegate, "wrapcheck") {
				t.Errorf("wrapcheck is delegated to golangci-lint (%v), want it run by vxlint", res.Delegate)
			}
			if it, ok := item(res, "wrapcheck"); !ok || it.Status != Migrated {
				t.Errorf("wrapcheck: item %+v, want Migrated", it)
			}
		})
	}
}

func TestWrapcheckWithSettingsItDoesNotReproduceStaysDelegated(t *testing.T) {
	cases := map[string]string{
		"ignore-sig-regexps":       "ignore-sig-regexps: [\"(unclosed\"]",
		"ignore-interface-regexps": "ignore-interface-regexps: [\"[a-\"]",
		"ignore-package-globs":     "ignore-package-globs: [\"[a-\"]",
		"word for a bool":          "report-internal-errors: \"sometimes\"",
	}
	for name, setting := range cases {
		t.Run(name, func(t *testing.T) {
			res, _ := migrated(t, wrapcheckOnly+"  settings:\n    wrapcheck:\n      "+setting+"\n")
			if !slices.Contains(res.Delegate, "wrapcheck") {
				t.Errorf("delegate %v, want wrapcheck: golangci-lint words or coerces it and vxlint would not", res.Delegate)
			}
		})
	}
}
