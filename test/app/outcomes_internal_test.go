package app

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/test/app/test2json"
)

func referenceOutcomes(stream []byte) []event {
	var out []event
	for line := range bytes.SplitSeq(stream, []byte("\n")) {
		if !bytes.Contains(line, []byte(`"Test":"`)) || !slices.ContainsFunc(outcomeActions, func(a []byte) bool { return bytes.Contains(line, a) }) {
			continue
		}
		var e event
		if json.Unmarshal(line, &e) == nil && e.Test != "" {
			out = append(out, event{Action: e.Action, Test: e.Test, Elapsed: e.Elapsed})
		}
	}
	return out
}

func outcomeCorpus(t *testing.T) map[string][]byte {
	t.Helper()
	files, err := filepath.Glob("test2json/testdata/*.test")
	if err != nil || len(files) == 0 {
		t.Fatalf("no testdata: %v", err)
	}
	corpus := map[string][]byte{}
	for _, f := range files {
		in, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for name, mode := range map[string]test2json.Mode{"plain": 0, "stamped": test2json.Timestamp} {
			var out bytes.Buffer
			c := test2json.NewConverter(&out, "example.com/p", mode)
			_, _ = c.Write(in)
			_ = c.Close()
			corpus[filepath.Base(f)+"/"+name] = out.Bytes()
		}
	}
	corpus["handwritten"] = []byte(strings.Join([]string{
		`{"Time":"2026-12-11T10:00:00Z","Action":"pass","Package":"p","Test":"TestA/with\"quote","Elapsed":0.25}`,
		`{"Time":"2026-12-11T10:00:00Z","Action":"fail","Package":"p","Test":"TestA/back\\slash\tandé☃","Elapsed":1e-3}`,
		`{"Time":"2026-12-11T10:00:00Z","Action":"skip","Package":"p","Test":"TestA/<angle>"}`,
		`{"Time":"2026-12-11T10:00:00Z","Action":"pass","Package":"p","Test":"TestA/日本語","Elapsed":12}`,
		`{"Time":"2026-12-11T10:00:00Z","Action":"output","Package":"p","Test":"TestA","Output":"{\"Test\":\"TestX\",\"Action\":\"pass\"}\n"}`,
		`{"Time":"2026-12-11T10:00:00Z","Action":"output","Package":"p","Test":"TestA","Output":"--- PASS: \"Test\":\"x\" \"Action\":\"fail\"\n"}`,
		`{"Action":"pass","Package":"p","Elapsed":3}`,
		`{"Action":"pass","Package":"p","Test":"","Elapsed":3}`,
		`{"Action":"pass","Test":"TestNoElapsed"}`,
		`{"Action":"pass","Test":"TestTruncated","Elapsed":0.1`,
		`{"Action":"pass","Test":"TestBadElapsed","Elapsed":"x"}`,
		`{"Action":"pass","Test":"TestBadEscape\q"}`,
		`not json "Test":"x" "Action":"pass"`,
		``,
	}, "\n"))
	return corpus
}

func TestOutcomesScanEqualsTheJSONDecode(t *testing.T) {
	for name, stream := range outcomeCorpus(t) {
		got, want := testOutcomes(stream), referenceOutcomes(stream)
		if !slices.Equal(got, want) {
			t.Errorf("%s: scan gave %+v, the JSON decode gave %+v", name, got, want)
		}
	}
}
