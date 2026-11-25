package shapes

import "net/http"

type Wrapper struct{ Embedded }

type PtrEmbedded struct{ *http.Header }

type Named = Alias

type Hdrs map[string][]string

func (Hdrs) Get(string) string { return "" }

func review(w Wrapper, p PtrEmbedded, n Named, hs Hdrs, k string) {
	_ = w.Get(http.CanonicalHeaderKey(k))
	_ = w.Header.Get(http.CanonicalHeaderKey(k))
	_ = p.Get(http.CanonicalHeaderKey(k))
	_ = n.Get(http.CanonicalHeaderKey(k))
	n.Set(http.CanonicalHeaderKey(k), "v")
	_ = hs.Get(http.CanonicalHeaderKey(k))
	f := http.Header.Get
	_ = f(nil, http.CanonicalHeaderKey(k))
	_ = (*Wrapper).Get
}
