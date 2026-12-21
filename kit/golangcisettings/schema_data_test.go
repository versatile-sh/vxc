package golangcisettings

import (
	"encoding/json"
	"os"
	"reflect"
	"runtime"
	"testing"
)

func TestSchemaDataIsSchemaJSON(t *testing.T) {
	raw, err := os.ReadFile("schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var want Schema
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	want.Defaults.Linters["gosec"].(map[string]any)["concurrency"] = runtime.GOMAXPROCS(0)
	got, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatal("schema_data.go is stale: run go generate in kit/golangcisettings")
	}
}

func TestVersionOneTypesLeaveTheSharedOnesAlone(t *testing.T) {
	c, err := load()
	if err != nil {
		t.Fatal(err)
	}
	before := len(c.typ)
	v1, err := loadV1()
	if err != nil {
		t.Fatal(err)
	}
	if v1 == c || len(c.typ) != before {
		t.Error("version 1 types were added to the value that version 2 readers share")
	}
	if v1.roots[true] == nil || v1.roots[false] == nil || v1.types[V1] == nil || v1.types[Linters] == nil {
		t.Error("version 1 needs the types of both versions")
	}
}
