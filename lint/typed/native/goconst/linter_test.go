package goconst

import "testing"

func TestIgnorePattern(t *testing.T) {
	if re, err := ignorePattern(nil); err != nil || re != nil {
		t.Fatalf("no patterns: got %v, %v", re, err)
	}
	if re, err := ignorePattern([]string{""}); err != nil || re != nil {
		t.Fatalf("one empty pattern: got %v, %v", re, err)
	}
	re, err := ignorePattern([]string{"^a", "b$"})
	if err != nil {
		t.Fatal(err)
	}
	if !re.MatchString("ax") || !re.MatchString("xb") || re.MatchString("xx") {
		t.Fatalf("joined pattern %q does not match as the hosted one does", re)
	}
	if _, err := ignorePattern([]string{"ok", "[bad"}); err == nil {
		t.Fatal("an invalid pattern must be a settings error, as in the hosted goconst")
	}
}

func TestConfigureRejectsInvalidRegex(t *testing.T) {
	_, err := Configure(map[string]any{"ignore-string-values": []any{"[bad"}})
	if err == nil || err.Error() != "error parsing regexp: missing closing ]: `[bad`" {
		t.Fatalf("got %v", err)
	}
}
