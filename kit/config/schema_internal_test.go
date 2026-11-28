package config

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestSchemaListsEveryConfigKey(t *testing.T) {
	raw, err := os.ReadFile("../../docs/vxlint.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Properties map[string]json.RawMessage `json:"properties"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	typ := reflect.TypeFor[layer[struct{}]]()
	for i := range typ.NumField() {
		key, _, _ := strings.Cut(typ.Field(i).Tag.Get("yaml"), ",")
		if key == "" || key == "-" {
			continue
		}
		if _, ok := schema.Properties[key]; !ok {
			t.Errorf("docs/vxlint.schema.json has no property %q, so editors flag it as unknown", key)
		}
	}
}
