package host_test

import "testing"

func TestPerfsprint(t *testing.T) {
	runHosted(t, "perfsprint", "perfsprint", map[string]any{})
	runHosted(t, "perfsprint", "perfsprintset", map[string]any{
		"integer-format": false, "int-conversion": false, "error-format": true, "err-error": true, "errorf": false,
		"string-format": true, "sprintf1": false, "strconcat": false, "bool-format": false, "hex-format": false,
		"concat-loop": false, "loop-other-ops": true,
	})
}
