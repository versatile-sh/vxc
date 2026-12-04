package a

import (
	"net/http"

	"example.com/handledresponse"
)

//bodyclose:handled
func handledResponse() (*http.Response, error) {
	return http.Get("http://example.com/")
}

func openResponse() (*http.Response, error) {
	return http.Get("http://example.com/")
}

func responseHandledDirectiveCallSites() {
	_, _ = handledResponse()
	_, _ = handledresponse.Get()
	_, _ = openResponse() //@ diag(re"response body must be closed")
}
