package scan

import (
	"go/build"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var edgeCases = []string{
	"",
	"\ufeff",
	"\ufeffpackage p\n",
	"\xff\xfepackage p",
	"\xfe\xffx",
	"package p\n",
	"package p",
	"x := 1\n",
	"return\n}\n",
	"a++\nb--\n",
	"x /* a\nb */ \ny",
	"x /* ab */ y\n",
	"x // c\r\ny",
	"/* unterminated",
	"// c\x00d\n",
	"\"a\x00b\"",
	"\"a\xffb\"",
	"x \"a\ufeffb\" y",
	"\"unterminated\n",
	"\"esc \\q \\x1 \\u12 \\377 \\400 \\uD800 \\U00110000\"",
	"'a' 'ab' '' '\\n' '\\'' '\\\"' '\\x41' '\\u00e9' 'é' '\n",
	"`raw\r\nstring` `unterminated",
	"0 1 09 0x 0xg 0b102 0o78 0_1 1__0 1_ 0x_1 0xA.8p1 0x1.8 1e 1e+ 1p3 0b1.0 .5 5. 1i 0xip 08i 1.5e10i",
	"0x1p-2 0X1P+2 0b0 0B1 0O7 0o_7 1_000_000 0e0 00 0.e1",
	"a.b ... .. . .5.x",
	"+ - * / % & | ^ << >> &^ += -= *= /= %= &= |= ^= <<= >>= &^= && || <- ++ -- == < > = ! ~ != <= >= := ( ) [ ] { } , ; : ?",
	"break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var",
	"héllo_wörld 日本語 x²  ٣x _x __ a1",
	"x := “quoted” \u00a0 \u2028 \x01 # $ @ \\ ?",
	"//line a.go:10\nx\n/*line b.go:5:6*/y\n//line :0\n//line x:y\n//line x:1:0\n//line c:99999999999999999999\n  //line z:3\n",
	"\ufeff\ufeff x",
	"x\r\n\r\ny\r",
	"/*/ x */ /**/ /***/ //",
	"var s = \"日本語\" // 日本語\n/* é */ x",
	"'\\",
	"\"\\",
	"1e5 1E5 0xE 0Xe+1 0x1p 08.5 09e1 0_8 0b_1 0_",
	"0x1F 0Xff 0xDEADbeef,0x1;0x1)\n0x0\n",
	"0x1\x00 0x1\x80 0x1\xff 0x1é 0x\xc3\xa9 0x1.0 0xAp1 0x1_0 0x1i 0x1g 0x 0x\n0xz 0x10x1 0xFFFFFFFFFFFFFFFFFFFF",
}

func TestEdgeCasesMatchGoScanner(t *testing.T) {
	var s Scanner
	for _, src := range edgeCases {
		if c := compare(&s, []byte(src)); c.diff != "" {
			t.Errorf("%q: %s", src, c.diff)
		}
	}
}

func TestGOROOTMatchesGoScanner(t *testing.T) {
	root := filepath.Join(build.Default.GOROOT, "src", "go")
	var s Scanner
	files := 0
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files++
		if c := compare(&s, src); c.diff != "" {
			t.Errorf("%s: %s", path, c.diff)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if files == 0 {
		t.Fatalf("no .go files under %s", root)
	}
}

func TestScanReusesBuffers(t *testing.T) {
	var s Scanner
	src := []byte("package p\n\nfunc f(a int) string { return \"x\" + `y` } // c\n")
	if err := s.Scan(src); err != nil {
		t.Fatal(err)
	}
	if n := testing.AllocsPerRun(100, func() { _ = s.Scan(src) }); n != 0 {
		t.Fatalf("allocations per Scan = %v, want 0", n)
	}
}

func FuzzScanner(f *testing.F) {
	for _, src := range edgeCases {
		f.Add([]byte(src))
	}
	var s Scanner
	f.Fuzz(func(t *testing.T, src []byte) {
		if c := compare(&s, src); c.diff != "" {
			t.Fatalf("%q: %s", src, c.diff)
		}
	})
}

func TestHexLiteralsMatchGoScanner(t *testing.T) {
	alphabet := []string{"0", "x", "1", "f", "F", "g", "_", ".", "p", "i", " ", "\n", "\x00", "\x80", "é", "+"}
	var s Scanner
	var walk func(prefix string, depth int)
	walk = func(prefix string, depth int) {
		if c := compare(&s, []byte(prefix)); c.diff != "" {
			t.Fatalf("%q: %s", prefix, c.diff)
		}
		if depth == 0 {
			return
		}
		for _, a := range alphabet {
			walk(prefix+a, depth-1)
		}
	}
	for _, head := range []string{"0x", "0X", "a 0x", "0x1 0X"} {
		walk(head, 3)
	}
}
