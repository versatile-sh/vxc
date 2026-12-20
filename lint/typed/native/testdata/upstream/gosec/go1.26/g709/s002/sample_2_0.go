package main

import (
	"encoding/xml"
	"net/http"
)

type Config struct {
	Key   string
	Value string
}

func handler(w http.ResponseWriter, r *http.Request) {
	data := r.FormValue("payload")
	var cfg Config
	xml.Unmarshal([]byte(data), &cfg) //@ diag("G104: Errors unhandled"), diag("G709: Unsafe deserialization of untrusted data via taint analysis: encoding/xml.Unmarshal")
	_ = cfg
}
