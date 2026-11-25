package lib

import "net/http"

type R struct{ H http.Header }

func Get() R { return R{} }

type Header = http.Header

type Own http.Header
