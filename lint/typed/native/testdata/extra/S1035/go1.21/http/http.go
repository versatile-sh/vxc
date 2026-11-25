package http

type Header map[string][]string

func (Header) Get(string) string { return "" }

func CanonicalHeaderKey(s string) string { return s }
