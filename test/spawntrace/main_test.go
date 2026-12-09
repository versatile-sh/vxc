package spawntrace

import (
	"os"
	"sync"
	"testing"
	"time"
)

const (
	childEnv  = "SPAWNTRACE_TEST_CHILD"
	exiterEnv = "SPAWNTRACE_TEST_EXITER"
)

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
	if dir := os.Getenv(exiterEnv); dir != "" {
		for range 6 {
			go func() {
				for {
					_, _ = os.ReadFile(dir + "/a.txt")
				}
			}()
		}
		time.Sleep(time.Duration(os.Getpid()%7) * time.Millisecond)
		os.Exit(0)
	}
	os.Exit(m.Run())
}
