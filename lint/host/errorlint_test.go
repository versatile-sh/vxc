package host_test

import "testing"

func TestErrorlint(t *testing.T) {
	runHosted(t, "errorlint", "errorlint", map[string]any{})
	runHosted(t, "errorlint", "errorlintoff", map[string]any{"errorf-multi": false, "asserts": false, "comparison": false})
	runHosted(t, "errorlint", "errorlintallowed", map[string]any{
		"allowed-errors":          []any{map[string]any{"err": "io.ErrUnexpectedEOF", "fun": "(*bufio.Reader).ReadString"}},
		"allowed-errors-wildcard": []any{map[string]any{"err": "io.ErrShortW", "fun": "(*bufio.Writer).Wr"}},
	})
}

func TestErrorlintErrorfOff(t *testing.T) {
	runHosted(t, "errorlint", "errorlintnoerrorf", map[string]any{"errorf": false})
}

func TestErrorlintAllowedListsStayWithTheirConfiguration(t *testing.T) {
	t.Parallel()
	allowed := map[string]any{"allowed-errors": []any{map[string]any{"err": "io.ErrUnexpectedEOF", "fun": "(*bufio.Reader).ReadString"}}}
	for n := range 6 {
		pkg, settings := "errorlintswitchoff", map[string]any{}
		if n%2 == 0 {
			pkg, settings = "errorlintswitch", allowed
		}
		t.Run(pkg, func(t *testing.T) {
			t.Parallel()
			runHosted(t, "errorlint", pkg, settings)
		})
	}
	t.Run("after", func(t *testing.T) { runHosted(t, "errorlint", "errorlintswitchoff", map[string]any{}) })
}
