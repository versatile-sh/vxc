package testenv

import "testing"

func TestReleasePoint(t *testing.T) {
	cases := []struct {
		name string
		tags []string
		want int
		ok   bool
	}{
		{"release", []string{"go1.1", "go1.26", "go1.27"}, 27, true},
		{"devel keeps the tags of the release in progress", []string{"go1.1", "go1.27", "go1.28"}, 28, true},
		{"trailing non release tags", []string{"go1.25", "goexperiment.foo"}, 25, true},
		{"none", []string{"purego"}, 0, false},
		{"empty", nil, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := releasePoint(tc.tags)
			if got != tc.want || ok != tc.ok {
				t.Fatalf("releasePoint(%v) = %d, %v; want %d, %v", tc.tags, got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestGo1PointIsRunningRelease(t *testing.T) {
	if Go1Point() < 27 {
		t.Fatalf("Go1Point() = %d on a toolchain that builds vxc", Go1Point())
	}
}
