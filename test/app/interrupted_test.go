package app_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/app"
	"github.com/versatile-sh/vxc/test/cost"
)

func TestAnInterruptedRunKeepsTheRecordedCosts(t *testing.T) {
	env(t)
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	body := "package s\n\nimport (\n\t\"os\"\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestA(t *testing.T) {\n\tif f := os.Getenv(\"BEGUN\"); f != \"\" {\n\t\tos.WriteFile(f, nil, 0o600)\n\t\ttime.Sleep(time.Minute)\n\t}\n\ttime.Sleep(1200 * time.Millisecond)\n}\n"
	write(t, dir, map[string]string{"go.mod": "module example.com/s\n\ngo 1.22\n", "s/s_test.go": body})
	if code, out, errOut := run(t, dir, "-all", "--", "-count=1"); code != 0 {
		t.Fatalf("code %d, out %q, err %q", code, out, errOut)
	}
	recorded := func() cost.Entry {
		e, ok := cost.Open(os.Getenv("VXTEST_CACHE"), dir).Get("example.com/s/s")
		if !ok {
			t.Fatal("no record")
		}
		return e
	}
	before := recorded()
	if before.Seconds < 1 {
		t.Fatalf("recorded %.2f s", before.Seconds)
	}
	begun := filepath.Join(t.TempDir(), "begun")
	t.Setenv("BEGUN", begun)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() {
		for ctx.Err() == nil {
			if _, err := os.Stat(begun); err == nil {
				cancel()
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
	if code := app.Test(ctx, dir, []string{"-all", "--", "-count=1"}, new(strings.Builder), new(strings.Builder)); code == 0 {
		t.Fatal("the interrupted run passed")
	}
	if after := recorded(); !reflect.DeepEqual(after, before) {
		t.Errorf("the interrupted run replaced the record %+v by %+v", before, after)
	}
}
