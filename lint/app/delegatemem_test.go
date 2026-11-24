package app

import (
	"strings"
	"testing"
)

func TestDelegateEnv(t *testing.T) {
	const gib = int64(1) << 30
	cases := []struct {
		name  string
		avail int64
		env   map[string]string
		want  string
	}{
		{"budget above own", 16 * gib, nil, "GOMEMLIMIT=14*GiB GOGC=100"},
		{"tight budget takes half", 3 * gib, nil, "GOMEMLIMIT=1610612736 GOGC=100"},
		{"unknown budget", 0, nil, "GOGC=100"},
		{"user limit wins", 16 * gib, map[string]string{"GOMEMLIMIT": "1GiB"}, "GOGC=100"},
		{"user gogc wins", 16 * gib, map[string]string{"GOGC": "50"}, "GOMEMLIMIT=14*GiB"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			want := strings.ReplaceAll(c.want, "14*GiB", "15032385536")
			got := strings.Join(delegateEnv(c.avail, 2*gib, func(k string) string { return c.env[k] }), " ")
			if got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

func TestDecodeIssuesStreams(t *testing.T) {
	in := `{"Issues":[{"FromLinter":"a","Text":"x","Pos":{"Filename":"f.go","Line":1,"Column":2}},{"FromLinter":"b","Text":"y","Pos":{"Filename":"g.go","Line":3,"Column":4}}],"Report":{"Linters":[1,2]}}`
	for _, c := range []struct {
		in   string
		want int
	}{{in, 2}, {`{"Issues":null}`, 0}, {``, 0}, {`{"Report":{},"Issues":[]}`, 0}} {
		n := 0
		if err := decodeIssues(strings.NewReader(c.in), func(golangciIssue) { n++ }); err != nil || n != c.want {
			t.Fatalf("%q: n=%d err=%v, want %d", c.in, n, err, c.want)
		}
	}
	if err := decodeIssues(strings.NewReader(`{"Issues":[{`), func(golangciIssue) {}); err == nil {
		t.Fatal("truncated output must fail")
	}
}
