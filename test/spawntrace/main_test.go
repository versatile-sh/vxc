package spawntrace

import (
	"os"
	"sync"
	"testing"
)

const childEnv = "SPAWNTRACE_TEST_CHILD"

func TestMain(m *testing.M) {
	Serve(os.Args)
	if dir := os.Getenv(childEnv); dir != "" {
		var wg sync.WaitGroup
		for range 8 {
			wg.Go(func() { _, _ = os.ReadFile(dir + "/a.txt") })
		}
		wg.Wait()
		os.Exit(0)
	}
	os.Exit(m.Run())
}
