package app

import (
	"context"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/cost"
	"github.com/versatile-sh/vxc/test/resultcache"
)

func TestRunMissedResolvesTheConverterOnlyForATest(t *testing.T) {
	var calls atomic.Int32
	conv := func() (string, error) {
		calls.Add(1)
		return "", nil
	}
	_, err := runMissed(context.Background(), conv, t.TempDir(), options{}, loaded{}, resultcache.Results{}, cost.Open("", ""), nil, nil, nil, nil, nil, tracing{}, nil, goFlags{}, nil, func(_ *load.Package, _ outcome) {}, io.Discard, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	if n := calls.Load(); n != 0 {
		t.Fatalf("the test2json build started %d time(s) with no test to run; it must wait for the first test", n)
	}
}
