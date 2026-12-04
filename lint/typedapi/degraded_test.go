package typedapi

import "testing"

func TestDegraded(t *testing.T) {
	cases := map[string]struct {
		o    Outcome
		want bool
	}{
		"clean":      {Outcome{}, false},
		"uncompiled": {Outcome{Uncompiled: true}, true},
		"dep errors": {Outcome{Stats: Stats{DepErrors: 1}}, true},
		"prefilter":  {Outcome{Stats: Stats{Prefilter: 1}}, true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := c.o.Degraded(); got != c.want {
				t.Fatalf("Degraded = %v, want %v", got, c.want)
			}
		})
	}
}
