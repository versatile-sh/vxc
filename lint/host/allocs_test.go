package host

import (
	"testing"

	"github.com/versatile-sh/vxc/lint/typedapi"
	"github.com/versatile-sh/vxc/parser/memguard"
)

func TestMisspellBuildsItsReplacerOnFirstRun(t *testing.T) {
	build := func() {
		if _, err := misspellLinter(typedapi.MisspellSettings{}); err != nil {
			t.Fatal(err)
		}
	}
	if b := memguard.BytesPerOp(build); b > 64<<10 {
		t.Fatalf("building the default misspell analyzer allocates %d bytes; the replacer must compile on first run, not when lint/host initializes", b)
	}
}
