package version

import (
	"go/build"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var checkerOnly = []string{
	"go1.27 use of promoted field %s in struct literal of type %s",
	"go1.21 clear",
	"go1.21 built-in %s",
	"go1.26 new(%s",
	"go1.17 unsafe.Add",
	"go1.17 unsafe.Slice",
	"go1.20 unsafe.SliceData",
	"go1.20 unsafe.String",
	"go1.20 unsafe.StringData",
	"go1.18 using type constraint %s",
	"go1.18 function instantiation",
	"go1.21 implicitly instantiated function as argument",
	"go1.21 implicitly instantiated function in assignment",
	"go1.21 partially instantiated function in assignment",
	"go1.18 type instantiation",
	"go1.13 " + "invalidOp+\"signed shift count %s",
	"go1.18 embedding constraint interface %s",
	"go1.18 embedding interface element %s",
	"go1.18 embedding non-interface type %s",
	"go1.18 predeclared %s",
}

var gateCall = regexp.MustCompile(`(?:verifyVersionf|versionErrorf)\([^,]+, go1_(\d+), "?([^)]*?)"?[,)]`)

func TestGateTableMatchesGoTypes(t *testing.T) {
	dir := filepath.Join(build.Default.GOROOT, "src", "go", "types")
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") || strings.HasSuffix(name, "errors.go") || strings.HasSuffix(name, "version.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range gateCall.FindAllStringSubmatch(string(src), -1) {
			found = append(found, "go1."+m[1]+" "+m[2])
		}
	}
	want := append([]string(nil), checkerOnly...)
	seen := map[string]bool{}
	for _, g := range Syntactic {
		key := g.Since + " " + g.Feature
		if !seen[key] {
			want = append(want, key)
			seen[key] = true
		}
	}
	sort.Strings(found)
	sort.Strings(want)
	found = dedupe(found)
	if strings.Join(found, "\n") != strings.Join(want, "\n") {
		t.Fatalf("go/types gates changed:\nsource:\n%s\n\ntables:\n%s", strings.Join(found, "\n"), strings.Join(want, "\n"))
	}
}

func dedupe(s []string) []string {
	out := s[:0]
	for i, v := range s {
		if i == 0 || v != s[i-1] {
			out = append(out, v)
		}
	}
	return out
}
