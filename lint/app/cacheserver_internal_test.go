package app

import (
	"bytes"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
)

var errServed = errors.New("served")

func TestCacheServerNeedsATokenOffLoopback(t *testing.T) {
	served := func(*http.Server, net.Listener) error { return errServed }
	for _, c := range []struct {
		addr, token string
		insecure    bool
		refused     bool
	}{
		{addr: "0.0.0.0:0", refused: true},
		{addr: ":0", refused: true},
		{addr: "[::]:0", refused: true},
		{addr: "0.0.0.0:0", token: "s3cret"},
		{addr: "0.0.0.0:0", insecure: true},
		{addr: "127.0.0.1:0"},
		{addr: "[::1]:0"},
		{addr: "localhost:0"},
		{addr: "example.com:0", refused: true},
		{addr: "10.0.0.5:0", refused: true},
	} {
		args := []string{"-addr", c.addr, "-dir", t.TempDir()}
		if c.insecure {
			args = append(args, "-insecure")
		}
		err := serveCache(args, c.token, io.Discard, served)
		if c.refused {
			if err == nil || !strings.Contains(err.Error(), "VXC_CACHE_TOKEN") {
				t.Errorf("%+v: %v, want a refusal that names VXC_CACHE_TOKEN", c, err)
			}
			continue
		}
		if !errors.Is(err, errServed) {
			t.Errorf("%+v: %v, want it to serve", c, err)
		}
	}
}

func TestTokenToAPlainHTTPRemoteWarnsOnce(t *testing.T) {
	tok := []string{"VXC_CACHE_TOKEN=s3cret"}
	for _, c := range []struct {
		remote  string
		environ []string
		warns   bool
	}{
		{"http://cache.example.com:7878/vxc", tok, true},
		{"http://10.0.0.5:7878/vxc", tok, true},
		{"https://cache.example.com/vxc", tok, false},
		{"http://127.0.0.1:7878/vxc", tok, false},
		{"http://localhost:7878/vxc", tok, false},
		{"http://cache.example.com:7878/vxc", nil, false},
		{"s3://bucket/vxc", tok, false},
		{"", tok, false},
	} {
		var errOut bytes.Buffer
		warnTokenInClear(c.remote, c.environ, &errOut)
		if n := strings.Count(errOut.String(), "warning:"); n != map[bool]int{true: 1, false: 0}[c.warns] {
			t.Errorf("%s %v: %q", c.remote, c.environ, errOut.String())
		}
	}
}
