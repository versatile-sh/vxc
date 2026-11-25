package host_test

import "testing"

func TestUsestdlibvars(t *testing.T) {
	runHosted(t, "usestdlibvars", "usestdlibvars", map[string]any{})
	runHosted(t, "usestdlibvars", "usestdlibvarsall", map[string]any{
		"http-method": false, "http-status-code": false, "time-date-month": true, "time-weekday": true, "time-month": true,
		"time-layout": true, "crypto-hash": true, "default-rpc-path": true, "sql-isolation-level": true,
		"tls-signature-scheme": true, "constant-kind": true,
	})
}
