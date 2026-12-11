package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAnchorsParseOnlyFilesThatImportAProcessCreator(t *testing.T) {
	var body strings.Builder
	body.WriteString("package p\n\nimport \"strings\"\n\n")
	for i := range 400 {
		fmt.Fprintf(&body, "func f%d(s string) string { return strings.ToUpper(s) + strings.ToLower(s) }\n", i)
	}
	plain := filepath.Join(t.TempDir(), "plain.go")
	if err := os.WriteFile(plain, []byte(body.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	spawning := filepath.Join(filepath.Dir(plain), "spawning.go")
	if err := os.WriteFile(spawning, []byte("package p\n\nimport \"os/exec\"\n\nfunc Run() { _ = exec.Command(\"x\") }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := anchors{}
	if allocs := testing.AllocsPerRun(5, func() { a.file("p", plain) }); allocs > 400 {
		t.Errorf("a file with no process-creating import took %.0f allocations, want its body left unparsed", allocs)
	}
	if len(a) != 0 {
		t.Errorf("a file with no process-creating import must anchor nothing, got %v", a)
	}
	a.file("p", spawning)
	if !a["p.Run"] {
		t.Errorf("a function that makes a process must stay an anchor, got %v", a)
	}
}

func TestTestOutcomesReadOnlyThePassFailAndSkipLinesOfTests(t *testing.T) {
	var stream strings.Builder
	for i := range 2000 {
		fmt.Fprintf(&stream, `{"Time":"2026-12-11T10:00:00Z","Action":"output","Package":"p","Test":"TestA","Output":"line %d \"Action\":\"pass\"\n"}`+"\n", i)
	}
	stream.WriteString(`{"Time":"2026-12-11T10:00:00Z","Action":"pass","Package":"p","Test":"TestA","Elapsed":0.25}` + "\n")
	stream.WriteString(`{"Time":"2026-12-11T10:00:00Z","Action":"skip","Package":"p","Test":"TestB","Elapsed":0}` + "\n")
	stream.WriteString(`{"Time":"2026-12-11T10:00:00Z","Action":"fail","Package":"p","Test":"TestC","Elapsed":1.5}` + "\n")
	stream.WriteString(`{"Time":"2026-12-11T10:00:00Z","Action":"pass","Package":"p","Elapsed":2}` + "\n")
	b := []byte(stream.String())
	got := testOutcomes(b)
	if len(got) != 3 || got[0].Test != "TestA" || got[0].Action != "pass" || got[0].Elapsed != 0.25 || got[1].Action != "skip" || got[2].Action != "fail" {
		t.Fatalf("outcomes %+v, want pass TestA, skip TestB, fail TestC", got)
	}
	if allocs := testing.AllocsPerRun(5, func() { testOutcomes(b) }); allocs > 400 {
		t.Errorf("reading outcomes took %.0f allocations for 2000 output lines, want output lines skipped undecoded", allocs)
	}
}
