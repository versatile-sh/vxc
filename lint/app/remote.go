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

func cacheServer(args []string, errOut io.Writer) error {
	return serveCache(args, os.Getenv(cache.TokenEnv), errOut, func(srv *http.Server, ln net.Listener) error { return srv.Serve(ln) })
}

func serveCache(args []string, token string, errOut io.Writer, serve func(*http.Server, net.Listener) error) error {
	fs := flag.NewFlagSet("vxlint cache-server", flag.ContinueOnError)
	fs.SetOutput(errOut)
	addr := fs.String("addr", "127.0.0.1:7878", "address to listen on")
	dir := fs.String("dir", "", "directory that holds the entries (required)")
	insecure := fs.Bool("insecure", false, "listen on a non-loopback address without "+cache.TokenEnv+", so any client that reaches it can read and write")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *dir == "" {
		return errors.New("vxlint cache-server needs -dir")
	}
	if token == "" && !*insecure && !loopback(*addr) {
		return fmt.Errorf("vxlint cache-server: %s is not a loopback address; set %s (clients send the same) or pass -insecure", *addr, cache.TokenEnv)
	}
	ln, err := new(net.ListenConfig).Listen(context.Background(), "tcp", *addr)
	if err != nil {
		return err
	}
	h := cache.Handler(cache.Dir(*dir))
	auth := "no token"
	if token != "" {
		h, auth = cache.Authorized(token, h), "token required"
	}
	fmt.Fprintf(errOut, "vxlint cache-server: http://%s, entries in %s, %s\n", ln.Addr(), *dir, auth)
	return serve(&http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}, ln)
}

func loopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	return err == nil && host != "" && cache.Loopback(context.Background(), host)
}

func warnTokenInClear(remote string, environ []string, errOut io.Writer) {
	if remote != "" && cache.TokenInClear(context.Background(), remote, environ) {
		fmt.Fprintf(errOut, "warning: -remote-cache sends %s in clear text to %s; use https (a reverse proxy) or a loopback address\n", cache.TokenEnv, remote)
	}
}
