package shapes

import (
	"net/http"

	"example.com/lib"
)

const key = "content-type"

const Good = "Content-Type"

type H http.Header

func headers(h http.Header, r *http.Request, al lib.Header, own lib.Own, mine H, m map[string][]string) {
	_ = h["foo"]
	_ = h["Foo"]
	_ = h[key]
	_ = h[Good]
	_ = h[(key)]
	_ = h[("x-y")]
	_ = h["x-"+"y"]
	_ = r.Header["accept"]
	_ = lib.Get().H["accept"]
	_ = al["etag"]
	_ = own["etag"]
	_ = mine["etag"]
	_ = m["etag"]
	_ = h[`raw-key`]
	_ = h["with space"]
	h["foo"] = nil
	h["foo"] = h["bar"]
	m["x"] = h["bar"]
	h["foo"], m["y"] = h["bar"], h["baz"]
	if v, ok := h["foo"]; ok {
		_ = v
	}
	f := func() []string { return h["inner"] }
	_ = f
	h["a"] = func() []string { return h["inner"] }()
}
