package shapes

import (
	"net/http"
	h2 "net/http"
	"net/textproto"

	fake "example.com/http"
)

type Embedded struct{ http.Header }

type Alias = http.Header

type Defined http.Header

func calls(h http.Header, r *http.Request, e Embedded, a Alias, d Defined, fh fake.Header, k string) {
	h.Add(http.CanonicalHeaderKey(k), "v")
	h.Del(http.CanonicalHeaderKey(k))
	_ = h.Get(http.CanonicalHeaderKey(k))
	h.Set(http.CanonicalHeaderKey(k), "v")
	_ = h.Values(http.CanonicalHeaderKey(k))
	_ = h.Get((http.CanonicalHeaderKey(k)))
	_ = h.Get((http.CanonicalHeaderKey)(k))
	_ = h.Get(http.CanonicalHeaderKey((k)))
	_ = (h.Get)(http.CanonicalHeaderKey(k))
	_ = r.Header.Get(http.CanonicalHeaderKey("a" + k))
	_ = h2.Header(h).Get(h2.CanonicalHeaderKey(k))
	_ = e.Get(http.CanonicalHeaderKey(k))
	_ = a.Get(http.CanonicalHeaderKey(k))
	_ = http.Header(d).Get(http.CanonicalHeaderKey(k))
	_ = http.Header.Get(h, http.CanonicalHeaderKey(k))
	_ = h.Get(textproto.CanonicalMIMEHeaderKey(k))
	_ = h.Get(k)
	_ = fh.Get(fake.CanonicalHeaderKey(k))
	_ = fh.Get(http.CanonicalHeaderKey(k))
	_ = h.Get(fake.CanonicalHeaderKey(k))
	c := http.CanonicalHeaderKey
	_ = h.Get(c(k))
	g := h.Get
	_ = g(http.CanonicalHeaderKey(k))
	h.Set(k, http.CanonicalHeaderKey(k))
}
