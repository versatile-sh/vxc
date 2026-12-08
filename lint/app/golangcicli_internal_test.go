package app

import (
	"flag"
	"io"
	"maps"
	"slices"
	"testing"
	"time"
)

func parsedOptions(t *testing.T, args []string) (map[string]string, string, error) {
	t.Helper()
	fs := flag.NewFlagSet("vxlint", flag.ContinueOnError)
	fs.Int("workers", 8, "")
	fs.String("tags", "", "")
	fs.String("config", "", "")
	fs.Bool("new", false, "")
	fs.Duration("timeout", 0, "")
	fs.String("new-from-rev", "", "")
	golangciAliases(fs)
	paths, err := parseLint(fs, args, io.Discard)
	if err != nil {
		return nil, "", err
	}
	root, err := lintRoot(paths)
	got := map[string]string{}
	fs.VisitAll(func(f *flag.Flag) {
		if slices.Contains([]string{"workers", "tags", "config", "new", "timeout", "new-from-rev"}, f.Name) {
			got[f.Name] = f.Value.String()
		}
	})
	return got, root, err
}

func TestGolangciCommandLinesParseToTheNativeOptions(t *testing.T) {
	for _, c := range []struct{ golangci, native []string }{
		{[]string{"./..."}, nil},
		{[]string{"-c", "ci.yml", "."}, []string{"-config", "ci.yml", "."}},
		{[]string{"--config=ci.yml"}, []string{"-config", "ci.yml"}},
		{[]string{"--build-tags", "a,b", "--build-tags", "c"}, []string{"-tags", "a,b,c"}},
		{[]string{"-j", "4"}, []string{"-workers", "4"}},
		{[]string{"--concurrency=4"}, []string{"-workers", "4"}},
		{[]string{"-n"}, []string{"-new"}},
		{[]string{"-v", "--verbose"}, nil},
		{[]string{"./pkg/...", "--timeout", "5m", "--new-from-rev=HEAD~1"}, []string{"-timeout", "5m", "-new-from-rev", "HEAD~1", "./pkg"}},
		{[]string{"./...", "./pkg/...", "cmd"}, []string{"."}},
		{[]string{"--", "-dir"}, []string{"--", "-dir"}},
	} {
		got, gotRoot, err := parsedOptions(t, c.golangci)
		if err != nil {
			t.Fatalf("%q: %v", c.golangci, err)
		}
		want, wantRoot, err := parsedOptions(t, c.native)
		if err != nil {
			t.Fatalf("%q: %v", c.native, err)
		}
		if !maps.Equal(got, want) || gotRoot != wantRoot {
			t.Errorf("%q = %v %q, %q = %v %q", c.golangci, got, gotRoot, c.native, want, wantRoot)
		}
	}
}

func TestRunConcurrencySetsWorkersUnlessAFlagDoes(t *testing.T) {
	d := &delegation{concurrency: 3, timeout: time.Minute}
	for _, c := range []struct {
		args []string
		d    *delegation
		want int
	}{
		{nil, d, 3},
		{nil, &delegation{}, 8},
		{nil, nil, 8},
		{[]string{"-j", "2"}, d, 2},
		{[]string{"-workers", "5"}, d, 5},
	} {
		fs := flag.NewFlagSet("vxlint", flag.ContinueOnError)
		workers := fs.Int("workers", 8, "")
		fs.String("config", "", "")
		fs.String("tags", "", "")
		fs.Bool("new", false, "")
		golangciAliases(fs)
		if _, err := parseLint(fs, c.args, io.Discard); err != nil {
			t.Fatal(err)
		}
		if got := configuredWorkers(fs, *workers, c.d); got != c.want {
			t.Errorf("%q with %+v = %d, want %d", c.args, c.d, got, c.want)
		}
	}
}
