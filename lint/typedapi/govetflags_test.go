package typedapi

import "testing"

func TestGovetFlagsAcceptTheFlagsOfThePassAndRefuseOthers(t *testing.T) {
	got, err := GovetFlags("printf", map[string]any{"funcs": []any{"a.F", "b.G"}})
	if err != nil || got["funcs"] != "a.F,b.G" {
		t.Fatalf("got %v, %v", got, err)
	}
	if _, err := GovetFlags("shadow", map[string]any{"nope": true}); err == nil || err.Error() != "govet analyzer shadow has no setting nope" {
		t.Errorf("an unknown setting gave %v", err)
	}
	if _, err := GovetFlags("nosuchpass", nil); err == nil || err.Error() != "govet has no analyzer nosuchpass" {
		t.Errorf("an unknown pass gave %v", err)
	}
}
