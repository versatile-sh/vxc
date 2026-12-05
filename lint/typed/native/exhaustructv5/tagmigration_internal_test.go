package exhaustructv5

import (
	"reflect"
	"testing"
)

func TestLookupTagReadsTagsAsReflectDoes(t *testing.T) {
	for _, tag := range []string{
		``,
		`exhaustruct:"optional"`,
		`json:"j" exhaustruct:"optional"`,
		`json:"j"   exhaustruct:"x,y"`,
		`exhaustruct:"a\"b"`,
		`exhaustruct:optional`,
		`exhaustruct:"optional`,
		`:"x" exhaustruct:"optional"`,
		`json:"j",exhaustruct:"optional"`,
		"exhaustruct:\"\\x\"",
		`exhaustruct:"first" exhaustruct:"second"`,
		"json:\"j\"\texhaustruct:\"optional\"",
		`  exhaustruct:""  `,
		`exhaustructx:"optional"`,
	} {
		gotValue, gotOK := lookupTag(tag, "exhaustruct")
		wantValue, wantOK := reflect.StructTag(tag).Lookup("exhaustruct")
		if gotValue != wantValue || gotOK != wantOK {
			t.Errorf("tag %q: lookupTag = %q, %v; reflect = %q, %v", tag, gotValue, gotOK, wantValue, wantOK)
		}
	}
}
