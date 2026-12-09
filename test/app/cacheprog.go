package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/test/cacheprog"
	"github.com/versatile-sh/vxc/test/spans"
)

// CacheProg runs vxtest cacheprog, the GOCACHEPROG server, on stdin and stdout; it returns the exit code.
func CacheProg(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("vxtest cacheprog", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", goCacheDir(defaultCache()), "local directory of the build outputs")
	remote := fs.String("remote", os.Getenv("VXTEST_REMOTE"), "remote cache: http(s)://host/path or s3://bucket/prefix")
	traceFile := fs.String("trace-spans", "", "append a span trace of the remote cache I/O as JSON lines to this file")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	srv := &cacheprog.Server{Local: cache.Dir(*dir), Now: time.Now}
	ctx := context.Background()
	if *traceFile != "" {
		if rec, err := spans.Open(*traceFile, time.Now); err == nil {
			ctx = rec.Context(ctx)
			defer func() { _ = rec.Close("vxtest cacheprog", nil) }()
		}
	}
	if *remote != "" {
		rs, err := cache.OpenRemote(*remote, os.Environ(), remoteContext)
		if err != nil {
			fmt.Fprintln(stderr, "vxtest cacheprog:", err)
			return 2
		}
		srv.Remote = traceRemote(ctx, cache.NewTolerant(rs))
	}
	if err := srv.Serve(stdin, stdout); err != nil {
		fmt.Fprintln(stderr, "vxtest cacheprog:", err)
		return 1
	}
	return 0
}

var remoteContext = cache.Context{Context: context.Background, Clock: time.Now}

func goCacheDir(resultCache string) string {
	if resultCache == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(resultCache), "go")
}

func (o options) cacheProgEnv() []string {
	if o.remote == "" {
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return nil
	}
	prog := exe + " cacheprog -dir " + goCacheDir(o.cacheRoot()) + " -remote " + o.remote
	if o.traceSpans != "" {
		prog += " -trace-spans " + o.traceSpans
	}
	return []string{"GOCACHEPROG=" + prog}
}

func (o options) cacheRoot() string {
	if o.cache != "" {
		return o.cache
	}
	return defaultCache()
}

func (o options) resultStore(ctx context.Context) cache.Store {
	local := cache.Dir(o.cache)
	if o.remote == "" {
		return local
	}
	rs, err := cache.OpenRemote(o.remote, os.Environ(), remoteContext)
	if err != nil {
		return local
	}
	return cache.Layered{Fast: local, Slow: traceRemote(ctx, cache.NewTolerant(rs))}
}

func (o options) binaries() binaries {
	if o.cache == "" {
		return ""
	}
	return binaries(filepath.Join(o.cache, "bin"))
}
