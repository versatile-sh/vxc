package migrate

import (
	"regexp"
	"strings"
	"testing"
)

func TestExclusionPresetSpecExamples(t *testing.T) {
	type example struct {
		preset     string
		linter     string
		msg        string
		suppressed bool
	}
	cases := []example{
		{"comments", "staticcheck", "ST1000: at least one file in a package should have a package comment", true},
		{"comments", "staticcheck", `ST1020: comment on exported function MyFunc should be of the form "MyFunc ..."`, true},
		{"comments", "staticcheck", `ST1021: comment on exported type MyType should be of the form "MyType ..." (with optional leading article)`, true},
		{"comments", "staticcheck", `ST1022: comment on exported var MyVar should be of the form "MyVar ..."`, true},
		{"comments", "staticcheck", "ST1005: error strings should not end with punctuation or newlines", false},
		{"comments", "staticcheck", "SA4011: ineffective break statement. Did you mean to break out of the outer loop?", false},
		{"comments", "revive", "package-comments: should have a package comment", true},
		{"comments", "revive", `package-comments: package comment should be of the form "Package sub ..."`, true},
		{"comments", "revive", "exported: exported function Exported should have comment or be unexported", true},
		{"comments", "revive", "exported: exported method T.ReadByte should have comment or be unexported", true},
		{"comments", "revive", "exported: exported const ExportedConst should have comment (or a comment on this block) or be unexported", true},
		{"comments", "revive", `exported: comment on exported type T should be of the form "T ..." (with optional leading article)`, true},
		{"comments", "revive", `exported: comment on exported function ExportedWithBadDoc should be of the form "ExportedWithBadDoc ..."`, true},
		{"comments", "revive", "var-naming: don't use underscores in Go names; var bad_name should be badName", false},
		{"comments", "govet", "stdmethods: method ReadByte() int should have signature ReadByte() (byte, error)", false},

		{"std-error-handling", "errcheck", "Error return value of `os.Remove` is not checked", true},
		{"std-error-handling", "errcheck", "Error return value of `os.RemoveAll` is not checked", true},
		{"std-error-handling", "errcheck", "Error return value of `os.Setenv` is not checked", true},
		{"std-error-handling", "errcheck", "Error return value of `os.Unsetenv` is not checked", true},
		{"std-error-handling", "errcheck", "Error return value of `f.Close` is not checked", true},
		{"std-error-handling", "errcheck", "Error return value of `w.Flush` is not checked", true},
		{"std-error-handling", "errcheck", "Error return value of `fmt.Fprintf` is not checked", true},
		{"std-error-handling", "errcheck", "Error return value of `fmt.Println` is not checked", true},
		{"std-error-handling", "errcheck", "Error return value of `os.Stdout.Write` is not checked", true},
		{"std-error-handling", "errcheck", "Error return value of `os.Stderr.Write` is not checked", true},
		{"std-error-handling", "errcheck", "error return value of 'f.close' is not checked", true},
		{"std-error-handling", "errcheck", "Error return value of `helper.Cloſe` is not checked", true},
		{"std-error-handling", "errcheck", "Error return value of `helper.Prİnt` is not checked", false},
		{"std-error-handling", "errcheck", "Error return value of `json.Unmarshal` is not checked", false},
		{"std-error-handling", "errcheck", "Error return value of `os.WriteFile` is not checked", false},
		{"std-error-handling", "errcheck", "Error return value of `f.CloseWithError` is not checked", false},
		{"std-error-handling", "errcheck", "Error return value of `os.RemoveTemp` is not checked", false},
		{"std-error-handling", "gosec", "G104: Errors unhandled", false},

		{"common-false-positives", "gosec", "G103: Use of unsafe calls should be audited", true},
		{"common-false-positives", "gosec", "G204: Subprocess launched with variable", true},
		{"common-false-positives", "gosec", "G204: Subprocess launched with variable as arg or cmd", true},
		{"common-false-positives", "gosec", "G304: Potential file inclusion via variable", true},
		{"common-false-positives", "gosec", "G301: Expect directory permissions to be 0750 or less", false},
		{"common-false-positives", "gosec", "G104: Errors unhandled", false},
		{"common-false-positives", "govet", "unsafeptr: possible misuse of unsafe.Pointer", false},

		{"legacy", "govet", "unsafeptr: possible misuse of unsafe.Pointer", true},
		{"legacy", "govet", "stdmethods: method ReadByte() int should have signature ReadByte() (byte, error)", true},
		{"legacy", "govet", "unmarshal: call of Unmarshal passes non-pointer as second argument", false},
		{"legacy", "staticcheck", "SA4011: ineffective break statement. Did you mean to break out of the outer loop?", true},
		{"legacy", "staticcheck", "ST1000: at least one file in a package should have a package comment", false},
		{"legacy", "gosec", "G104: Errors unhandled", true},
		{"legacy", "gosec", "G301: Expect directory permissions to be 0750 or less", true},
		{"legacy", "gosec", "G302: Expect file permissions to be 0600 or less", true},
		{"legacy", "gosec", "G307: Expect file permissions to be 0600 or less", true},
		{"legacy", "gosec", "G306: Expect WriteFile permissions to be 0600 or less", false},
		{"legacy", "gosec", "G103: Use of unsafe calls should be audited", false},
		{"legacy", "errcheck", "Error return value of `f.Close` is not checked", false},
	}

	for _, tc := range cases {
		var p plan
		d := &doc{path: ".golangci.yml"}
		p.presets(d, []string{tc.preset}, nil)
		if d.err != nil {
			t.Fatalf("preset %q unexpected error: %v", tc.preset, d.err)
		}
		matched := false
		for _, drop := range p.drops {
			re, err := regexp.Compile(drop.Text)
			if err != nil {
				t.Fatalf("preset %q invalid regex %q: %v", tc.preset, drop.Text, err)
			}
			for _, l := range drop.Linters {
				if l == tc.linter && re.MatchString(tc.msg) {
					matched = true
				}
			}
		}
		if matched != tc.suppressed {
			t.Errorf("preset=%q linter=%q msg=%q: got suppressed=%v, want %v", tc.preset, tc.linter, tc.msg, matched, tc.suppressed)
		}
	}
}

func TestExclusionPresetValidationAndDeduplication(t *testing.T) {
	for _, bad := range []string{"nope", "bogus", "Comments", "LEGACY"} {
		var p plan
		d := &doc{path: ".golangci.yml"}
		p.presets(d, []string{bad}, nil)
		want := "invalid preset: " + bad
		if d.err == nil || !strings.Contains(d.err.Error(), want) {
			t.Errorf("preset %q: err = %v, want substring %q", bad, d.err, want)
		}
	}

	var pOnce, pDup plan
	d1, d2 := &doc{path: ".golangci.yml"}, &doc{path: ".golangci.yml"}
	pOnce.presets(d1, []string{"legacy"}, nil)
	pDup.presets(d2, []string{"legacy", "legacy"}, nil)
	if d1.err != nil || d2.err != nil {
		t.Fatalf("unexpected error: %v / %v", d1.err, d2.err)
	}
	if len(pOnce.drops) != len(pDup.drops) {
		t.Errorf("duplicate preset expanded %d rules, want %d", len(pDup.drops), len(pOnce.drops))
	}

	var pEmpty plan
	dEmpty := &doc{path: ".golangci.yml"}
	pEmpty.presets(dEmpty, nil, nil)
	if dEmpty.err != nil || len(pEmpty.drops) != 0 {
		t.Errorf("empty presets: err=%v drops=%d", dEmpty.err, len(pEmpty.drops))
	}
}
