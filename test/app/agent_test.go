package app_test

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/app"
)

var failingA = map[string]string{"a/a.go": "package a\n\nfunc A() int { return 2 }\n"}

func fixtureRun(t *testing.T) app.Run {
	t.Helper()
	raw, err := os.ReadFile("testdata/agent_stream.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	rc := app.RunContext{Root: "/repo", Cwd: "/repo", Dirs: map[string]string{"example.com/m/p": "/repo/p", "example.com/m/q": "/repo/q", "example.com/m/r": "/repo/r"}}
	counts, failures, text := app.FailuresOf(raw, rc)
	return app.Run{Exit: 1, Wall: 1.23456, Selected: []string{"example.com/m/p", "example.com/m/q", "example.com/m/r"}, Counts: &counts, Failures: failures, Text: text}
}

func golden(t *testing.T, name, got string) {
	t.Helper()
	want, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Fatalf("%s differs\n--- got\n%s\n--- want\n%s", name, got, want)
	}
}

func TestAgentFormatGolden(t *testing.T) {
	var out bytes.Buffer
	if err := app.RenderAgent(&out, fixtureRun(t)); err != nil {
		t.Fatal(err)
	}
	golden(t, "agent.golden", out.String())
}

func TestFailuresTextGolden(t *testing.T) {
	golden(t, "agent_text.golden", fixtureRun(t).Text)
}

func TestAgentFormatPrintsOnlyFailuresAndOneSummaryLine(t *testing.T) {
	dir := repo(t)
	write(t, dir, failingA)
	code, out, _ := run(t, dir, "-since", "HEAD", "-format", "agent")
	lines := strings.Split(strings.TrimSpace(out), "\n")
	var sum struct {
		Passed, Failed, Exit int
		Selected             []string
	}
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &sum); err != nil {
		t.Fatalf("last line is not JSON: %q", out)
	}
	if code != 1 || sum.Exit != 1 || sum.Failed != 1 || sum.Passed != 1 || len(sum.Selected) != 2 {
		t.Fatalf("code %d summary %+v out %q", code, sum, out)
	}
	for _, want := range []string{"FAIL example.com/m/b TestB\n", "at b/b_test.go:7\n", "rerun: vxtest ./b -- -run '^TestB$'\n"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %q", want, out)
		}
	}
	for _, banned := range []string{"--- FAIL", "=== RUN", "\"Action\""} {
		if strings.Contains(out, banned) {
			t.Fatalf("agent output carries %q: %q", banned, out)
		}
	}
}

func TestAgentFormatPassingRunIsOneSummaryLine(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{"c/c.go": "package c\n\nconst X = 1\n"})
	code, out, _ := run(t, dir, "-since", "HEAD", "-format", "agent")
	if code != 0 || strings.Count(out, "\n") != 1 || !strings.HasPrefix(out, `{"schema":"vxtest.summary/v1","passed":`) || !strings.Contains(out, `"exit":0`) {
		t.Fatalf("code %d out %q", code, out)
	}
}

func TestAgentFormatReportsBuildErrorsWithFileAndLine(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{"c/c.go": "package c\n\nvar X int = \"s\"\n"})
	code, out, errOut := run(t, dir, "-since", "HEAD", "-format", "agent")
	if code != 1 || !strings.Contains(out, "BUILD example.com/m/c\nat c/c.go:3") || !strings.Contains(out, "rerun: vxtest ./c\n") {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
}

func TestLastReprintsTheFailuresOfTheLastRun(t *testing.T) {
	dir := repo(t)
	write(t, dir, failingA)
	_, agentOut, _ := run(t, dir, "-since", "HEAD", "-format", "agent")
	last := func(args ...string) (int, string, string) {
		var out, errOut bytes.Buffer
		code := app.LastCmd(t.Context(), dir, args, &out, &errOut)
		return code, out.String(), errOut.String()
	}
	if code, out, errOut := last("-format", "agent"); code != 0 || out != agentOut {
		t.Fatalf("agent: code %d err %q\n got %q\nwant %q", code, errOut, out, agentOut)
	}
	if code, out, _ := last("-format", "text"); code != 0 || !strings.Contains(out, "--- FAIL: TestB") || !strings.Contains(out, "FAIL\texample.com/m/b") {
		t.Fatalf("text: code %d out %q", code, out)
	}
	code, out, _ := last("-format", "json")
	var got app.Run
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 || got.Exit != 1 || len(got.Failures) != 1 || got.Failures[0].Test != "TestB" {
		t.Fatalf("json: code %d err %v out %q", code, err, out)
	}
	if code, _, errOut := last("-format", "xml"); code != 2 || !strings.Contains(errOut, "unknown format") {
		t.Fatalf("bad format: code %d err %q", code, errOut)
	}
}

func TestLastAfterATextRunKeepsItsFailures(t *testing.T) {
	dir := repo(t)
	write(t, dir, failingA)
	run(t, dir, "-since", "HEAD")
	var out, errOut bytes.Buffer
	if code := app.LastCmd(t.Context(), dir, []string{"-format", "agent"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "FAIL example.com/m/b TestB") {
		t.Fatalf("code %d out %q err %q", code, out.String(), errOut.String())
	}
}

func TestLastWithoutARunIsAnError(t *testing.T) {
	dir := repo(t)
	var out, errOut bytes.Buffer
	if code := app.LastCmd(t.Context(), dir, nil, &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "no recorded run") {
		t.Fatalf("code %d out %q err %q", code, out.String(), errOut.String())
	}
}

func TestDefaultOutputCarriesNoAgentSummary(t *testing.T) {
	dir := repo(t)
	write(t, dir, failingA)
	_, out, _ := run(t, dir, "-since", "HEAD")
	if strings.Contains(out, `"exit"`) || strings.Contains(out, "rerun:") {
		t.Fatalf("default output changed: %q", out)
	}
}

func TestExplainNamesTheImportChain(t *testing.T) {
	dir := repo(t)
	write(t, dir, failingA)
	_, _, errOut := run(t, dir, "-dry-run", "-explain", "-since", "HEAD")
	if !strings.Contains(errOut, "example.com/m/b  go a/a.go via example.com/m/a [example.com/m/b imports example.com/m/a]") {
		t.Fatalf("explain: %q", errOut)
	}
}

func TestImportChainIsTheShortestPath(t *testing.T) {
	graph := map[string][]string{"x": {"y", "z"}, "y": {"w"}, "z": {"w"}, "w": {"v"}}
	got := strings.Join(app.ImportChain(graph, "x", "v"), ">")
	if got != "x>y>w>v" && got != "x>z>w>v" {
		t.Fatalf("chain %q", got)
	}
	if app.ImportChain(graph, "v", "x") != nil || len(app.ImportChain(graph, "x", "x")) != 1 {
		t.Fatal("no path or same package")
	}
}

func TestViewModelRendersAtAFixedWidth(t *testing.T) {
	now := time.Date(2026, 12, 11, 10, 0, 10, 0, time.UTC)
	m := app.ViewModel{
		Base: "origin/main", Selected: 4, Total: 12, Workers: 2, Start: now.Add(-10 * time.Second),
		Running:  map[string]time.Time{"example.com/m/slow": now.Add(-3 * time.Second), "example.com/m/b": now.Add(-1 * time.Second)},
		Costs:    map[string]float64{"example.com/m/slow": 5, "example.com/m/b": 1, "example.com/m/z": 4},
		Pending:  []string{"example.com/m/z"},
		Done:     1,
		Failed:   1,
		Cached:   1,
		Failures: []string{"example.com/m/a  TestA"},
	}
	want := []string{
		"vxtest  base origin/main  selected 4 of 12 packages",
		"done 1/4  failed 1  cached 1  eta 3.0s  elapsed 10.0s",
		"  running  example.com/m/slow  3.0s",
		"  running  example.com/m/b  1.0s",
		"  FAIL  example.com/m/a  TestA",
	}
	if got := m.Render(80, now, false); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s", strings.Join(got, "\n"))
	}
	narrow := m.Render(20, now, false)
	for _, l := range narrow {
		if n := len([]rune(l)); n > 20 {
			t.Fatalf("line of %d columns in %q", n, l)
		}
	}
	if narrow[0] != "vxtest  base origin~" {
		t.Fatalf("narrow header %q", narrow[0])
	}
	if colored := m.Render(80, now, true); !strings.HasPrefix(colored[0], "\x1b[1m") || !strings.HasSuffix(colored[0], "\x1b[0m") {
		t.Fatalf("color: %q", colored[0])
	}
	if plain := m.Render(80, now, false); strings.Contains(strings.Join(plain, ""), "\x1b") {
		t.Fatal("plain rendering carries escape codes")
	}
}

func TestViewModelCapsRunningAndFailureRows(t *testing.T) {
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	m := app.ViewModel{Base: "b", Selected: 30, Total: 30, Start: now, Running: map[string]time.Time{}}
	for i := range 12 {
		m.Running[strings.Repeat("p", i+1)] = now
		m.Failures = append(m.Failures, strings.Repeat("f", i+1))
	}
	got := strings.Join(m.Render(80, now, false), "\n")
	if !strings.Contains(got, "and 4 more running") || !strings.Contains(got, "7 earlier failures") || !strings.Contains(got, "eta ?") {
		t.Fatalf("got\n%s", got)
	}
}
