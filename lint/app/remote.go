package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
)

var remoteSchemes = map[string]func(u *url.URL, env map[string]string) (cache.Store, error){
	"http":  plainHTTP,
	"https": plainHTTP,
	"s3":    s3Store,
}

func plainHTTP(u *url.URL, _ map[string]string) (cache.Store, error) {
	return cache.Verified{Store: cache.HTTP{Base: u.String(), Client: &http.Client{Timeout: 30 * time.Second}, Context: context.Background}}, nil
}

func s3Store(u *url.URL, env map[string]string) (cache.Store, error) {
	region := env["AWS_REGION"]
	if region == "" {
		region = "us-east-1"
	}
	endpoint := env["AWS_ENDPOINT_URL"]
	if endpoint == "" {
		endpoint = "https://s3." + region + ".amazonaws.com"
	}
	if env["AWS_ACCESS_KEY_ID"] == "" || env["AWS_SECRET_ACCESS_KEY"] == "" {
		return nil, errors.New("s3 remote cache: set AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY")
	}
	base := strings.TrimSuffix(endpoint, "/") + "/" + u.Host + "/" + strings.Trim(u.Path, "/")
	signer := cache.S3{AccessKey: env["AWS_ACCESS_KEY_ID"], SecretKey: env["AWS_SECRET_ACCESS_KEY"], Region: region}
	return cache.Verified{Store: cache.HTTP{Base: base, Client: &http.Client{Timeout: 30 * time.Second}, Signer: signer, Clock: time.Now, Context: context.Background}}, nil
}

func remoteStore(spec string, environ []string) (cache.Store, error) {
	u, err := url.Parse(spec)
	if err != nil {
		return nil, fmt.Errorf("remote cache %q: %w", spec, err)
	}
	open, ok := remoteSchemes[u.Scheme]
	if !ok {
		return nil, fmt.Errorf("remote cache %q: unknown scheme; known: %s", spec, known(remoteSchemes))
	}
	if environ == nil {
		environ = os.Environ()
	}
	env := map[string]string{}
	for _, kv := range environ {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	return open(u, env)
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
