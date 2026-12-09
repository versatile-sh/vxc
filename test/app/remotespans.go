package app

import (
	"context"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/test/resultcache"
	"github.com/versatile-sh/vxc/test/spans"
)

type remoteSpans struct {
	ctx context.Context
	cache.Store
}

func (r remoteSpans) Get(k cache.Key) ([]byte, bool, error) {
	_, sp := spans.Start(r.ctx, "remote", "get")
	v, ok, err := r.Store.Get(k)
	sp.Str("result", lookupResult(ok && err == nil))
	sp.Int("bytes", int64(len(v)))
	sp.End()
	return v, ok, err
}

func (r remoteSpans) Put(k cache.Key, v []byte) error {
	_, sp := spans.Start(r.ctx, "remote", "put")
	err := r.Store.Put(k, v)
	sp.Int("bytes", int64(len(v)))
	sp.End()
	return err
}

func traceRemote(ctx context.Context, s cache.Store) cache.Store {
	if !spans.On(ctx) {
		return s
	}
	return remoteSpans{ctx: ctx, Store: s}
}

func withSpans(ctx context.Context, r resultcache.Results) resultcache.Results {
	l, ok := r.Store.(cache.Layered)
	if !ok {
		return r
	}
	rs, ok := l.Slow.(remoteSpans)
	if !ok {
		return r
	}
	rs.ctx = ctx
	l.Slow = rs
	r.Store = l
	return r
}
