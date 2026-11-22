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

func plainHTTP(u *url.URL, _ map[string]string, c Context) (Store, error) {
	return Verified{Store: HTTP{Base: u.String(), Client: &http.Client{Timeout: 30 * time.Second}, Context: c.Context}}, nil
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
	signer := S3{AccessKey: env["AWS_ACCESS_KEY_ID"], SecretKey: env["AWS_SECRET_ACCESS_KEY"], Region: region}
	return Verified{Store: HTTP{Base: base, Client: &http.Client{Timeout: 30 * time.Second}, Signer: signer, Clock: c.Clock, Context: c.Context}}, nil
}

// OpenRemote returns the remote Store that spec names: an http or https URL of a server such as cache.Handler, or
// s3://bucket/prefix signed with the AWS_* variables of environ (KEY=value pairs).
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
	return open(u, env, c)
}
