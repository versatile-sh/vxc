package typedapi_test

import (
	"testing"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestDecodeMusttagIgnoresUnknownEntryKeysAndCoerces(t *testing.T) {
	s, err := typedapi.DecodeMusttag(map[string]any{"functions": []any{map[string]any{"name": "a.F", "tag": 5, "arg-pos": "1", "extra": true}}})
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Functions; len(got) != 1 || got[0] != (typedapi.MusttagFunction{Name: "a.F", Tag: "5", ArgPos: 1}) {
		t.Fatalf("functions %+v", got)
	}
	if _, err := typedapi.DecodeMusttag(map[string]any{"functions": []any{map[string]any{"arg-pos": "x"}}}); err == nil {
		t.Fatal("arg-pos x must fail as golangci-lint's decoding does")
	}
	if _, err := typedapi.DecodeMusttag(map[string]any{"function": 1}); err == nil {
		t.Fatal("an unknown top-level key is still reported")
	}
}
