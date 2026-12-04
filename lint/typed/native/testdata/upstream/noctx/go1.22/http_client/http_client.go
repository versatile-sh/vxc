package http_client

import (
	"net/http"
)

func _() {
	const url = "http://example.com"
	cli := &http.Client{}

	http.Get(url) //@ diag(re`net/http\.Get must not be called. use net/http\.NewRequestWithContext and \(\*net/http.Client\)\.Do\(\*http.Request\)`)
	_ = http.Get  // OK
	f := http.Get // OK
	f(url)        //@ diag(re`net/http\.Get must not be called. use net/http\.NewRequestWithContext and \(\*net/http.Client\)\.Do\(\*http.Request\)`)

	http.Head(url)          //@ diag(re`net/http\.Head must not be called. use net/http\.NewRequestWithContext and \(\*net/http.Client\)\.Do\(\*http.Request\)`)
	http.Post(url, "", nil) //@ diag(re`net/http\.Post must not be called. use net/http\.NewRequestWithContext and \(\*net/http.Client\)\.Do\(\*http.Request\)`)
	http.PostForm(url, nil) //@ diag(re`net/http\.PostForm must not be called. use net/http\.NewRequestWithContext and \(\*net/http.Client\)\.Do\(\*http.Request\)`)

	cli.Get(url) //@ diag(re`\(\*net/http\.Client\)\.Get must not be called. use \(\*net/http.Client\)\.Do\(\*http.Request\)`)
	_ = cli.Get  // OK
	m := cli.Get // OK
	m(url)       //@ diag(re`\(\*net/http\.Client\)\.Get must not be called. use \(\*net/http.Client\)\.Do\(\*http.Request\)`)

	cli.Head(url)          //@ diag(re`\(\*net/http\.Client\)\.Head must not be called. use \(\*net/http.Client\)\.Do\(\*http.Request\)`)
	cli.Post(url, "", nil) //@ diag(re`\(\*net/http\.Client\)\.Post must not be called. use \(\*net/http.Client\)\.Do\(\*http.Request\)`)
	cli.PostForm(url, nil) //@ diag(re`\(\*net/http\.Client\)\.PostForm must not be called. use \(\*net/http.Client\)\.Do\(\*http.Request\)`)
}
