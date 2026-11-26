package shapes

import (
	"net/http"
	h "net/http"

	fake "example.com/http"
)

const code = 404

func shapes(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "x", 404)
	http.Error(w, "x", (403))
	http.Error(w, "x", +403)
	http.Error(w, "x", -404)
	http.Error(w, "x", 0x193)
	http.Error(w, "x", 0o624)
	http.Error(w, "x", code)
	http.Error(w, "x", 200)
	http.Error(w, "x", 299)
	http.Error(w, "x", 418)
	http.Error(w, "x", http.StatusOK)
	(http.Error)(w, "x", 505)
	h.Error(w, "x", 501)
	http.Redirect(w, r, "/", 301)
	http.Redirect(w, r, "/", 308)
	_ = http.StatusText(100)
	_ = http.StatusText(511)
	_ = http.StatusText(999)
	_ = http.RedirectHandler("/", 307)
	_ = fake.StatusText(403)
	f := http.StatusText
	_ = f(403)
	_ = http.StatusText(4_03)
	_ = http.StatusText('a')
	_ = http.StatusText(1 << 62)
	defer http.Error(w, "x", 502)
}
