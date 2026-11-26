package host_test

import "testing"

func TestGinkgolinter(t *testing.T) {
	runHosted(t, "ginkgolinter", "ginkgolinter", map[string]any{})
	runHosted(t, "ginkgolinter", "ginkgolinterquiet", map[string]any{"suppress-len-assertion": true})
}
