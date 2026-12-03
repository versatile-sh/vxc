package typedapi

import (
	"slices"
	"testing"
)

func TestWithoutUnknownKeysKeepsTheOtherSettings(t *testing.T) {
	in := map[string]any{"check-type-assertions": true, "ignore": "fmt:.*", "check-exported": true}
	got, dropped, err := WithoutUnknownKeys("errcheck", in)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(dropped)
	if !slices.Equal(dropped, []string{"check-exported", "ignore"}) || got["check-type-assertions"] != true || len(got) != 1 {
		t.Fatalf("got %v dropped %v", got, dropped)
	}
	if len(in) != 3 {
		t.Fatalf("the input changed: %v", in)
	}
	f, dropped, err := WithoutUnknownKeys("forbidigo", map[string]any{"forbid": []any{map[string]any{"pattern": "^a$", "message": "m"}, map[string]any{"pattern": "^b$", "message": "n"}}})
	if err != nil || !slices.Equal(dropped, []string{"forbid[0].message", "forbid[1].message"}) {
		t.Fatalf("forbidigo: %v dropped %v err %v", f, dropped, err)
	}
	if _, dropped, err := WithoutUnknownKeys("errcheck", map[string]any{"check-blank": "x y"}); err == nil || len(dropped) > 0 {
		t.Fatalf("a wrong type is still an error: dropped %v err %v", dropped, err)
	}
}

func TestWithoutUnknownKeysHasNoBudgetAndReadsDottedKeys(t *testing.T) {
	var forbid []any
	for range 70 {
		forbid = append(forbid, map[string]any{"pattern": "^a$", "message": "m"})
	}
	got, dropped, err := WithoutUnknownKeys("forbidigo", map[string]any{"forbid": forbid})
	if err != nil || len(dropped) != 70 || len(got["forbid"].([]any)) != 70 {
		t.Fatalf("70 unknown keys: dropped %d err %v", len(dropped), err)
	}
	got, dropped, err = WithoutUnknownKeys("errcheck", map[string]any{"check-blank": true, "a.b": 1})
	if err != nil || !slices.Equal(dropped, []string{"a.b"}) || got["check-blank"] != true {
		t.Fatalf("a dotted key: %v dropped %v err %v", got, dropped, err)
	}
}
