package build

import (
	"errors"
	"fmt"
	"slices"
	"testing"
)

func TestPackageFlagsGiveTheTestedPackageTheLastMatchingValue(t *testing.T) {
	p := Package{ImportPath: "example.com/m/a", Dir: "/w/a"}
	cases := []struct {
		name  string
		flags PackageFlags
		want  []string
	}{
		{"none", nil, nil},
		{"command line", PackageFlags{"-N -l"}, []string{"-N", "-l"}},
		{"empty clears", PackageFlags{"-N", ""}, []string{}},
		{"import path", PackageFlags{"example.com/m/a=-l"}, []string{"-l"}},
		{"other package", PackageFlags{"example.com/m/b=-l"}, nil},
		{"wildcard", PackageFlags{"example.com/m/...=-l"}, []string{"-l"}},
		{"wildcard parent", PackageFlags{"example.com/m/a/...=-l"}, []string{"-l"}},
		{"all", PackageFlags{"all=-N"}, []string{"-N"}},
		{"std", PackageFlags{"std=-N"}, nil},
		{"last match wins", PackageFlags{"all=-N", "example.com/m/a=-l", "example.com/m/b=-m"}, []string{"-l"}},
		{"relative dir", PackageFlags{"./a=-l"}, []string{"-l"}},
		{"relative wildcard", PackageFlags{"./...=-l"}, []string{"-l"}},
		{"relative other dir", PackageFlags{"./b=-l"}, nil},
		{"relative above", PackageFlags{"../x/...=-l"}, nil},
		{"quoted args", PackageFlags{`-X 'a.b=c d'`}, []string{"-X", "a.b=c d"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := c.flags.For(p, "/w")
			if err != nil || !slices.Equal(got, c.want) || (got == nil) != (c.want == nil) {
				t.Fatalf("For = %q, %v; want %q", got, err, c.want)
			}
		})
	}
}

func TestMalformedPackageFlagsAreLeftToGo(t *testing.T) {
	for _, v := range []string{"=-N", "'a'=-N", "nopattern", `-X "a`, "work=-l", "tool=-l"} {
		if _, err := (PackageFlags{v}).For(Package{ImportPath: "m/a"}, "/w"); !errors.Is(err, ErrUnsupported) {
			t.Errorf("%q: err = %v, want ErrUnsupported", v, err)
		}
	}
}

func TestListedFlagsScopeCommandLineValuesAndRebaseRelativePatterns(t *testing.T) {
	flags := PackageFlags{"-N", "./a/...=-l", "all=-m", "../up=-B"}
	got, err := flags.listed("gcflags", "/w", "/w/b", []string{"m/a", "m/b"})
	want := []string{"-gcflags=m/a=-N", "-gcflags=m/b=-N", "-gcflags=../a/...=-l", "-gcflags=all=-m", "-gcflags=../../up=-B"}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("listed = %q, %v; want %q", got, err, want)
	}
	got, _ = PackageFlags{"./=-l", "./b/c=-N"}.listed("asmflags", "/w", "/w/b", nil)
	if want := []string{"-asmflags=..=-l", "-asmflags=./c=-N"}; !slices.Equal(got, want) {
		t.Fatalf("listed = %q, want %q", got, want)
	}
}

func TestListFlagsRefuseAnArgumentListTooLongForTheOS(t *testing.T) {
	var pkgs []string
	for i := range 6000 {
		pkgs = append(pkgs, fmt.Sprintf("example.com/m/pkg%05d/sub", i))
	}
	_, err := Instrument{Gcflags: PackageFlags{"-N"}, Cmdline: pkgs}.listFlags("linux", "amd64", "/w")
	if !errors.Is(err, ErrUnsupported) {
		t.Fatalf("err = %v, want ErrUnsupported", err)
	}
}

func TestTrimpathRewritesTheSourceDirectoryToTheImportPath(t *testing.T) {
	in := Instrument{Trimpath: true}
	main := Package{ImportPath: "example.com/m/a", Dir: "/w/a", ModulePath: "example.com/m"}
	if got, want := in.trimRewrite(main, "example.com/m/a_test"), "/w/a=>example.com/m/a_test;"; got != want {
		t.Errorf("main module: %q, want %q", got, want)
	}
	dep := Package{ImportPath: "example.com/d/x", Dir: "/mod/example.com/d@v1.2.0/x", ModulePath: "example.com/d", ModuleVersion: "v1.2.0"}
	if got, want := in.trimRewrite(dep, "example.com/d/x"), "/mod/example.com/d@v1.2.0/x=>example.com/d@v1.2.0/x;"; got != want {
		t.Errorf("versioned module: %q, want %q", got, want)
	}
	if got := (Instrument{}).trimRewrite(main, "example.com/m/a"); got != "" {
		t.Errorf("without -trimpath: %q", got)
	}
}
