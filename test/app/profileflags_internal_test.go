package app

import "testing"

func TestKeptTestBinaryGetsTheExecutableSuffixOnlyOnWindows(t *testing.T) {
	for goos, want := range map[string]string{"windows": ".exe", "linux": "", "darwin": ""} {
		if got := exeSuffix(goos); got != want {
			t.Fatalf("%s: got %q want %q", goos, got, want)
		}
	}
}
