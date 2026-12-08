package cache

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

// Context gives each remote request its context and Clock stamps the requests a Signer signs.
type Context struct {
	Context func() context.Context
	Clock   func() time.Time
}

var remoteSchemes = map[string]func(u *url.URL, env map[string]string, c Context) (Store, error){
	"http":  plainHTTP,
	"https": plainHTTP,
	"s3":    s3Store,
}

// TokenEnv names the variable that holds the bearer token a cache server requires and its http(s) clients send.
const TokenEnv = "VXC_CACHE_TOKEN"

// ReadOnlyEnv names the variable that, set to 1 or true, makes a client read the remote cache and never write it.
const ReadOnlyEnv = "VXC_CACHE_READONLY"

func plainHTTP(u *url.URL, env map[string]string, c Context) (Store, error) {
	h := HTTP{Base: u.String(), Client: &http.Client{Timeout: 30 * time.Second}, Clock: c.Clock, Context: c.Context}
	if t := env[TokenEnv]; t != "" {
		h.Signer = Bearer{Token: t}
	}
	return Verified{Store: h}, nil
}

func s3Store(u *url.URL, env map[string]string, c Context) (Store, error) {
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
	signer := S3{AccessKey: env["AWS_ACCESS_KEY_ID"], SecretKey: env["AWS_SECRET_ACCESS_KEY"], Region: region, SessionToken: env["AWS_SESSION_TOKEN"]}
	return Verified{Store: HTTP{Base: base, Client: &http.Client{Timeout: 30 * time.Second}, Signer: signer, Clock: c.Clock, Context: c.Context}}, nil
}

// TokenInClear reports whether a client of spec would send the VXC_CACHE_TOKEN of environ over plain http to a host
// that is not a loopback address, where anyone on the path can read it.
func TokenInClear(ctx context.Context, spec string, environ []string) bool {
	u, err := url.Parse(spec)
	if err != nil || u.Scheme != "http" || !slices.ContainsFunc(environ, func(kv string) bool {
		k, v, _ := strings.Cut(kv, "=")
		return k == TokenEnv && v != ""
	}) {
		return false
	}
	return !Loopback(ctx, u.Hostname())
}

// OpenRemote returns the remote Store spec names: http(s), sent VXC_CACHE_TOKEN of environ as a bearer token, or
// s3://bucket/prefix signed with its AWS_* variables; with VXC_CACHE_READONLY at 1 or true it never writes.
func OpenRemote(spec string, environ []string, c Context) (Store, error) {
	u, err := url.Parse(spec)
	if err != nil {
		return nil, fmt.Errorf("remote cache %q: %w", spec, err)
	}
	open, ok := remoteSchemes[u.Scheme]
	if !ok {
		return nil, fmt.Errorf("remote cache %q: unknown scheme; known: %s", spec, strings.Join(slices.Sorted(maps.Keys(remoteSchemes)), ", "))
	}
	env := map[string]string{}
	for _, kv := range environ {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	s, err := open(u, env, c)
	if err != nil {
		return nil, err
	}
	if v := strings.ToLower(env[ReadOnlyEnv]); v == "1" || v == "true" {
		s = ReadOnly{Store: s}
	}
	return s, nil
}
