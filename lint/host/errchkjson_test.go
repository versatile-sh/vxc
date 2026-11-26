package host_test

import "testing"

func TestErrchkjson(t *testing.T) {
	runHosted(t, "errchkjson", "errchkjson", map[string]any{})
	runHosted(t, "errchkjson", "errchkjsonset", map[string]any{"check-error-free-encoding": true, "report-no-exported": true})
}
