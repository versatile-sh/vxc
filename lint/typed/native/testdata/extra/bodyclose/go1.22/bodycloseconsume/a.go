package bodycloseconsume

import "net/http"

func closedOnly() {
	res, err := http.Get("https://example.com") // want "response body must be closed and consumed"
	if err != nil {
		return
	}
	defer res.Body.Close()
}
