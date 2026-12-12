package test2json

import (
	"bytes"
	"encoding/json"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var awkward = []string{
	"", "x", "TestA/sub_test", "with space", "quote\"inside", "back\\slash", "<tag>&amp;", "tab\there\nnewline\rreturn",
	"\x00\x01\x08\x0c\x1f\x7f", "café ☃ \U0001f600", "line sep para", "bad\xffutf8\xc3(", "trunc\xe2\x82",
	"\xed\xa0\x80surrogate", strings.Repeat("long output line ", 200), "=== RUN   TestA\n--- PASS: TestA (0.00s)\n",
	"�", "\xef\xbf\xbd", "{\"Action\":\"pass\"}", "ÿĀ߿ࠀ￿",
}

var elapsedValues = []float64{0, 1, -1, 0.25, 1e-7, 1e-6, 9.999999e-7, 123456789.123456789, 1e20, 1e21, 1.5e300, 5e-324, math.MaxFloat64, math.SmallestNonzeroFloat64, 0.000001, 0.1 + 0.2, math.Copysign(0, -1), 12, 100, 1e-9, 3.14159}

func zoned(offset int, nsec int, year int) time.Time {
	return time.Date(year, time.December, 11, 10, 30, 45, nsec, time.FixedZone("z", offset))
}

var timeValues = []time.Time{
	time.Date(2026, time.December, 11, 10, 0, 0, 0, time.UTC),
	zoned(-3*3600, 123456789, 2026), zoned(5*3600+30*60, 100, 2026), zoned(0, 120000000, 2026), zoned(-12*3600, 999999999, 1), zoned(14*3600, 0, 9999),
	zoned(0, 0, 0), zoned(0, 0, 10000), zoned(0, 0, -1), zoned(3600+30, 0, 2026), zoned(25*3600, 0, 2026),
}

func referenceLine(e *event) []byte {
	js, err := json.Marshal(e)
	if err != nil {
		return nil
	}
	return append(js, '\n')
}

func encoded(e *event) []byte {
	js, ok := appendEvent(nil, e)
	if !ok {
		var err error
		if js, err = json.Marshal(e); err != nil {
			return nil
		}
	}
	return append(js, '\n')
}

func sameAsJSON(t *testing.T, e *event) {
	t.Helper()
	got, want := encoded(e), referenceLine(e)
	if !bytes.Equal(got, want) {
		t.Errorf("event %+v\nhand-written: %q\nencoding/json: %q", e, got, want)
	}
}

func TestEncodeEveryFieldLikeEncodingJSON(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	pick := func() string { return awkward[rng.Intn(len(awkward))] }
	for range 20000 {
		e := &event{Action: []string{"run", "pass", "fail", "skip", "output", "start", "bench", "pause", "cont", "attr", "build-output", pick()}[rng.Intn(12)], Package: pick(), Test: pick(), OutputType: pick(), Key: pick(), Value: pick(), Path: pick()}
		if rng.Intn(2) == 0 {
			tm := timeValues[rng.Intn(len(timeValues))]
			e.Time = &tm
		}
		if rng.Intn(2) == 0 {
			v := elapsedValues[rng.Intn(len(elapsedValues))]
			e.Elapsed = &v
		}
		if rng.Intn(3) != 0 {
			out := textBytes(pick())
			if rng.Intn(5) == 0 {
				out = textBytes{}
			}
			e.Output = &out
		}
		sameAsJSON(t, e)
	}
}

func TestEncodeNonFiniteElapsedFallsBackToTheEncodingError(t *testing.T) {
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		e := &event{Action: "pass", Elapsed: &v}
		if _, ok := appendEvent(nil, e); ok {
			t.Errorf("elapsed %v was encoded by hand; encoding/json refuses it", v)
		}
		if encoded(e) != nil || referenceLine(e) != nil {
			t.Errorf("elapsed %v: both paths must fail the same way", v)
		}
	}
}

func TestEncodeLeavesNothingBehindWhenItGivesUp(t *testing.T) {
	tm := zoned(0, 0, 10000)
	prefix := []byte("keep")
	got, ok := appendEvent(prefix, &event{Time: &tm, Action: "pass"})
	if ok || string(got) != "keep" {
		t.Errorf("appendEvent = %q, %v; want the prefix untouched and false", got, ok)
	}
}

func TestEncodeConvertedCorpusLikeEncodingJSON(t *testing.T) {
	files, err := filepath.Glob("testdata/*.test")
	if err != nil || len(files) == 0 {
		t.Fatalf("no testdata: %v", err)
	}
	for _, f := range files {
		in, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, mode := range []Mode{0, Timestamp} {
			var out bytes.Buffer
			c := NewConverter(&out, "example.com/p", mode)
			_, _ = c.Write(in)
			_ = c.Close()
			for line := range bytes.SplitSeq(bytes.TrimSuffix(out.Bytes(), []byte("\n")), []byte("\n")) {
				var e event
				if err := json.Unmarshal(line, &e); err != nil {
					t.Fatalf("%s: %v", f, err)
				}
				if got := encoded(&e); !bytes.Equal(got, append(bytes.Clone(line), '\n')) && !bytes.Equal(got, referenceLine(&e)) {
					t.Errorf("%s: re-encoded %q, converter wrote %q", f, got, line)
				}
			}
		}
	}
}

func FuzzEncodeEvent(f *testing.F) {
	f.Add("pass", "p", "TestA", "out\n", "kind", "k", "v", "/path", 0.5, int64(1700000000), int32(123), int32(-10800))
	f.Add("output", "<p>", "T\xff", " ", "", "", "", "", 1e21, int64(-62135596800), int32(0), int32(0))
	f.Fuzz(func(t *testing.T, action, pkg, test, out, typ, key, value, path string, elapsed float64, sec int64, nsec, zone int32) {
		tm := time.Unix(sec, int64(nsec)%1_000_000_000).In(time.FixedZone("z", int(zone)%(26*3600)))
		o := textBytes(out)
		e := &event{Action: action, Package: pkg, Test: test, Output: &o, OutputType: typ, Key: key, Value: value, Path: path, Elapsed: &elapsed, Time: &tm}
		sameAsJSON(t, e)
	})
}

func (b *textBytes) UnmarshalText(text []byte) error {
	*b = append((*b)[:0], text...)
	return nil
}
