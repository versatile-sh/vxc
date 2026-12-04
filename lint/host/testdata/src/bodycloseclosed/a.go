package bodycloseclosed

import "net/http"

func closedOnly() {
	res, err := http.Get("https://example.com")
	if err != nil {
		return
	}
	defer res.Body.Close()
}
