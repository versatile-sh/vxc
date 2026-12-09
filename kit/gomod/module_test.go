package gomod_test

import (
	"testing"

	"github.com/versatile-sh/vxc/kit/gomod"
)

func TestEscapePath(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"example.com/m", "example.com/m"},
		{"github.com/Azure/azure-sdk", "github.com/!azure/azure-sdk"},
		{"github.com/BurntSushi/toml", "github.com/!burnt!sushi/toml"},
		{"example.com/m/v2", "example.com/m/v2"},
		{"gopkg.in/yaml.v3", "gopkg.in/yaml.v3"},
		{"example.com/a_b~c", "example.com/a_b~c"},
		{"", ""},
		{"m", ""},
		{"Example.com/m", ""},
		{"example.com//m", ""},
		{"example.com/m/", ""},
		{"-example.com/m", ""},
		{"example.com/.m", ""},
		{"example.com/m.", ""},
		{"example.com/m+x", ""},
		{"example.com/é", ""},
		{"example.com/m/v1", ""},
		{"example.com/m/v0", ""},
		{"example.com/con", ""},
		{"example.com/m~1", ""},
		{"example.com/\xff", ""},
	} {
		got, err := gomod.EscapePath(tc.in)
		if tc.want == "" {
			if err == nil {
				t.Errorf("EscapePath(%q) = %q, want an error", tc.in, got)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("EscapePath(%q) = %q, %v; want %q", tc.in, got, err, tc.want)
		}
	}
}

func TestEscapeVersion(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"v1.0.0", "v1.0.0"},
		{"v1.0.0-RC1", "v1.0.0-!r!c1"},
		{"v0.0.0-20200101000000-abcdefABCDEF", "v0.0.0-20200101000000-abcdef!a!b!c!d!e!f"},
		{"v2.0.0+incompatible", "v2.0.0+incompatible"},
		{"", ""},
		{"v1!", ""},
		{"v1/2", ""},
		{"..", ""},
		{"v1.", ""},
		{"aux", ""},
		{"v1é", ""},
	} {
		got, err := gomod.EscapeVersion(tc.in)
		if tc.want == "" {
			if err == nil {
				t.Errorf("EscapeVersion(%q) = %q, want an error", tc.in, got)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("EscapeVersion(%q) = %q, %v; want %q", tc.in, got, err, tc.want)
		}
	}
}

func TestCheckFilePath(t *testing.T) {
	for _, tc := range []struct {
		in string
		ok bool
	}{
		{"a/b.go", true},
		{"x y.txt", true},
		{"é.go", true},
		{"-a", true},
		{".hidden", true},
		{"a/[b]{c}=@!#$%&+,^~_", true},
		{"", false},
		{"a//b", false},
		{"/a", false},
		{"a/", false},
		{"..", false},
		{"a/./b", false},
		{"a.", false},
		{"con.txt", false},
		{"LPT1", false},
		{"lpt0", true},
		{"COM10", true},
		{"a:b", false},
		{`a\b`, false},
		{"a*b", false},
		{"\xff", false},
		{"日本", true},
		{"á", false},
	} {
		if err := gomod.CheckFilePath(tc.in); (err == nil) != tc.ok {
			t.Errorf("CheckFilePath(%q) = %v, want ok %v", tc.in, err, tc.ok)
		}
	}
}

func TestCompare(t *testing.T) {
	for _, tc := range []struct {
		v, w string
		want int
	}{
		{"v1.0.0", "v1.0.0", 0},
		{"v1", "v1.0.0", 0},
		{"v1.2", "v1.2.0", 0},
		{"v1.0.0", "v1.0.1", -1},
		{"v1.10.0", "v1.9.0", 1},
		{"v10.0.0", "v9.0.0", 1},
		{"v1.0.0-alpha", "v1.0.0", -1},
		{"v1.0.0-alpha", "v1.0.0-alpha.1", -1},
		{"v1.0.0-alpha.1", "v1.0.0-alpha.beta", -1},
		{"v1.0.0-alpha.beta", "v1.0.0-beta", -1},
		{"v1.0.0-beta.2", "v1.0.0-beta.11", -1},
		{"v1.0.0-beta.11", "v1.0.0-rc.1", -1},
		{"v1.0.0-rc.1", "v1.0.0", -1},
		{"v1.0.0-1", "v1.0.0-a", -1},
		{"v1.0.0+build.1", "v1.0.0", 0},
		{"v2.0.0+incompatible", "v2.0.0", 0},
		{"v0.0.0-20200101000000-abcdef123456", "v0.0.0", -1},
		{"v0.0.0-20200101000000-abcdef123456", "v0.0.0-20210101000000-abcdef123456", -1},
		{"bad", "v0.0.0", -1},
		{"bad", "alsobad", 0},
		{"", "v1.0.0", -1},
		{"v01.0.0", "v0.0.0", -1},
		{"v1.0.0-01", "v0.0.0", -1},
		{"v1.0.0-", "v0.0.0", -1},
		{"v1.0.0-a..b", "v0.0.0", -1},
		{"v1.0.0+", "v0.0.0", -1},
		{"v1.0.0+a+b", "v0.0.0", -1},
		{"v1.2-pre", "v0.0.0", -1},
		{"v1.0.0-a+01", "v1.0.0-a", 0},
		{"1.0.0", "v0.0.0", -1},
	} {
		if got := gomod.Compare(tc.v, tc.w); got != tc.want {
			t.Errorf("Compare(%q, %q) = %d, want %d", tc.v, tc.w, got, tc.want)
		}
		if got := gomod.Compare(tc.w, tc.v); got != -tc.want {
			t.Errorf("Compare(%q, %q) = %d, want %d", tc.w, tc.v, got, -tc.want)
		}
	}
}
