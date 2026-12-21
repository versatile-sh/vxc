package promlinter

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func TestFullNameJoinsAsTheClientLibrary(t *testing.T) {
	parts := []string{"", "a", "b_c"}
	for _, namespace := range parts {
		for _, subsystem := range parts {
			for _, name := range parts {
				if got, want := fullName(namespace, subsystem, name), prometheus.BuildFQName(namespace, subsystem, name); got != want {
					t.Errorf("fullName(%q, %q, %q) = %q, want %q", namespace, subsystem, name, got, want)
				}
			}
		}
	}
}
