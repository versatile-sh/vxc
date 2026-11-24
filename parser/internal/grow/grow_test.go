package grow

import "testing"

func TestExtraKeepsElementsAndGrows(t *testing.T) {
	s := []uint32{1, 2, 3}
	s = Extra(s, 1)
	if cap(s) < 4 || len(s) != 3 || s[0] != 1 || s[2] != 3 {
		t.Fatalf("got len %d cap %d %v", len(s), cap(s), s)
	}
	before := &s[0]
	s = Extra(s, 2)
	if &s[0] != before {
		t.Fatal("reallocated with room to spare")
	}
	s = Extra(s, 100)
	if cap(s) < 103 {
		t.Fatalf("cap %d below the request", cap(s))
	}
}

func TestToNeverShrinks(t *testing.T) {
	s := make([]byte, 2, 10)
	if got := To(s, 4); cap(got) != 10 {
		t.Fatalf("cap %d", cap(got))
	}
}

func TestProjected(t *testing.T) {
	for _, tc := range []struct{ c, done, total, limit, want int }{
		{1000, 0, 100, 5000, 1500},
		{1000, 100, 100, 5000, 1500},
		{1000, 10, 100, 5000, 5000},
		{1000, 50, 100, 1e6, 2250},
		{1000, 90, 100, 1e6, 1500},
		{10, 1, 100, 1e6, 1125},
	} {
		if got := Projected(tc.c, tc.done, tc.total, tc.limit); got != tc.want {
			t.Errorf("Projected(%d, %d, %d, %d) = %d, want %d", tc.c, tc.done, tc.total, tc.limit, got, tc.want)
		}
	}
}
