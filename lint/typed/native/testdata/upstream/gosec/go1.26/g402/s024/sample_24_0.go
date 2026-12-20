// InsecureSkipVerify set through a *tls.Config
package main

import "crypto/tls"

func main() {
	cfg := &tls.Config{}
	cfg.InsecureSkipVerify = true //@ diag("G402: TLS InsecureSkipVerify set to true.")
	_ = cfg
}
