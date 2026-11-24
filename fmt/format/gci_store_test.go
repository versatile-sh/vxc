package format_test

import (
	"bytes"
	"testing"

	gciconfig "github.com/daixiang0/gci/pkg/config"
	"github.com/daixiang0/gci/pkg/gci"
	gcilog "github.com/daixiang0/gci/pkg/log"

	"github.com/versatile-sh/vxc/fmt/format"
)

var gciStoreCases = []string{
	"package p\n\nimport (\n\t\"os\"\n\t\"example.com/x\"\n\t\"fmt\"\n)\n\nvar _ = fmt.Sprint\n",
	"package p\n\nimport (\n\t\"fmt\"\n\n\t\"os\"\n)\n\nvar _ = fmt.Sprint\n",
	"package p\n\nimport \"os\"\nimport \"fmt\"\n\nvar _ = os.Args\n",
	"package p\n\nimport (\n\t// doc\n\t\"os\" // line\n\t/* b */ f \"fmt\"\n\t\"example.com/x\" // t\n)\n",
	"// Package p.\npackage p\n\n// #include <stdio.h>\nimport \"C\"\nimport (\n\t\"os\"\n\t\"fmt\"\n)\n",
	"package p\n\nimport (\n\t\"os\"\n\t. \"fmt\"\n\t_ \"example.com/y\"\n\t\"example.com/x\"\n)\n",
	"package p\n\nimport \"os\"\n\nvar _ = os.Args\n",
	"package p\n\nfunc f() {}\n",
	"package p\n\nimport (\n\t\"os\"; \"fmt\"\n)\n",
	"package p\n\nimport (\n\t\"os\"\n\t`fmt`\n)\n\nvar x   = 1\n",
	"package p\r\n\r\nimport (\r\n\t\"os\"\r\n\t\"fmt\"\r\n)\r\n",
}

func TestGciFormatMatchesGci(t *testing.T) {
	gcilog.InitLogger()
	cfg, err := gciconfig.YamlConfig{SectionStrings: []string{"standard", "default", "prefix(example.com)"}}.Parse()
	if err != nil {
		t.Fatal(err)
	}
	var c format.Checker
	proved := 0
	for _, src := range gciStoreCases {
		out, ok := c.GciFormat([]byte(src), cfg)
		if !ok {
			continue
		}
		proved++
		_, want, err := gci.LoadFormat([]byte(src), "x.go", *cfg)
		if err != nil || !bytes.Equal(out, want) {
			t.Errorf("GciFormat differs from gci (err %v)\nsrc:\n%s\ngot:\n%s\nwant:\n%s", err, src, out, want)
		}
	}
	t.Logf("proved %d of %d", proved, len(gciStoreCases))
	if proved == 0 {
		t.Fatal("no case was proved")
	}
}
