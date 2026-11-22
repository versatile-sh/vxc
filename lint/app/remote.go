package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
)

func remoteStore(spec string, environ []string) (cache.Store, error) {
	if environ == nil {
		environ = os.Environ()
	}
	return cache.OpenRemote(spec, environ, cache.Context{Context: context.Background, Clock: time.Now})
}

func cacheServer(args []string, errOut io.Writer) error {
	fs := flag.NewFlagSet("vxlint cache-server", flag.ContinueOnError)
	fs.SetOutput(errOut)
	addr := fs.String("addr", "127.0.0.1:7878", "address to listen on")
	dir := fs.String("dir", "", "directory that holds the entries (required)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *dir == "" {
		return errors.New("vxlint cache-server needs -dir")
	}
	ln, err := new(net.ListenConfig).Listen(context.Background(), "tcp", *addr)
	if err != nil {
		return err
	}
	fmt.Fprintf(errOut, "vxlint cache-server: http://%s, entries in %s\n", ln.Addr(), *dir)
	srv := &http.Server{Handler: cache.Handler(cache.Dir(*dir)), ReadHeaderTimeout: 10 * time.Second}
	return srv.Serve(ln)
}
