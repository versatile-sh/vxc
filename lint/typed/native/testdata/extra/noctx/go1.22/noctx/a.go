package noctx

import "net/http"

func A() {
	_, _ = http.Get("http://x")                    // want `net/http\.Get must not be called\. use net/http\.NewRequestWithContext and \(\*net/http\.Client\)\.Do\(\*http\.Request\)`
	_, _ = http.NewRequest("GET", "http://x", nil) // want `net/http\.NewRequest must not be called\. use net/http\.NewRequestWithContext`
}
