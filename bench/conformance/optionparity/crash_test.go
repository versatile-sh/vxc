package optionparity

import "testing"

func TestCrashFindsEveryPanicVxlintPrints(t *testing.T) {
	for _, c := range []struct{ stderr, want string }{
		{"example.com/m/gfree: wrapcheck: panic: type parameter bound more than once\ngoroutine 371 [running]:", "panic: type parameter bound more than once"},
		{"panic: runtime error: index out of range\n\ngoroutine 1 [running]:", "panic: runtime error: index out of range"},
		{"fatal error: concurrent map writes", "fatal error: concurrent map writes"},
		{"level=warning msg=\"[runner] the panic linter is unknown\"", ""},
		{"", ""},
	} {
		if got := Crash(Result{Exit: 3, Stderr: c.stderr}); got != c.want {
			t.Errorf("Crash(%q) = %q, want %q", c.stderr, got, c.want)
		}
	}
}
