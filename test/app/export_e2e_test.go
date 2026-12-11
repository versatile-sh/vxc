package app_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestReportJUnitAndOTLPOfAFailingRun(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{"a/a.go": "package a\n\nfunc A() int { return 2 }\n"})
	var mu sync.Mutex
	paths := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		paths[r.URL.Path] = string(raw)
		mu.Unlock()
	}))
	defer srv.Close()
	out := t.TempDir()
	report, junit := filepath.Join(out, "r.json"), filepath.Join(out, "j.xml")
	code, _, errOut := run(t, dir, "-since", "HEAD", "-report", report, "-junit", junit, "-otlp", srv.URL, "--", "-count=1")
	if code != 1 {
		t.Fatalf("code %d err %q, want 1", code, errOut)
	}
	raw, err := os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"schema": "vxtest.report/v1"`, `"package": "example.com/m/b"`, `"name": "TestB"`, `"outcome": "fail"`, `"exit_code": 1`, `"class"`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("report lacks %s:\n%s", want, raw)
		}
	}
	xmlRaw, err := os.ReadFile(junit)
	if err != nil || !strings.Contains(string(xmlRaw), `<testcase classname="example.com/m/b" name="TestB"`) || !strings.Contains(string(xmlRaw), "<failure") {
		t.Fatalf("junit %v:\n%s", err, xmlRaw)
	}
	mu.Lock()
	defer mu.Unlock()
	if !strings.Contains(paths["/v1/traces"], `"name":"test TestB"`) || !strings.Contains(paths["/v1/metrics"], "vxtest.run.duration") {
		t.Fatalf("receiver got %v", paths)
	}
}

func TestOTLPFailureKeepsTheExitCode(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{"c/c.go": "package c\n\nconst X = 1\n"})
	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close()
	code, _, errOut := run(t, dir, "-since", "HEAD", "-otlp", dead.URL, "--", "-count=1")
	if code != 0 || strings.Count(errOut, "otlp export") != 1 {
		t.Fatalf("code %d err %q, want 0 with one export warning", code, errOut)
	}
}

func TestOTLPWarningHidesTheEndpointSecrets(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{"c/c.go": "package c\n\nconst X = 1\n"})
	dead := httptest.NewServer(http.NotFoundHandler())
	host := strings.TrimPrefix(dead.URL, "http://")
	dead.Close()
	code, _, errOut := run(t, dir, "-since", "HEAD", "-otlp", "http://user:pw@"+host+"/p?token=QUERYSECRET", "--", "-count=1")
	if code != 0 || !strings.Contains(errOut, "otlp export") {
		t.Fatalf("code %d err %q", code, errOut)
	}
	for _, leak := range []string{"user:pw", "pw@", "QUERYSECRET"} {
		if strings.Contains(errOut, leak) {
			t.Errorf("stderr shows %q: %q", leak, errOut)
		}
	}
}
