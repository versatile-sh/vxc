package testdata

import (
	"example.com/proto"
)

func testIssue21(t *proto.Test) {
	// Invalid

	var _ bool = *t.OptBool                              //@ diag(re`avoid direct access to proto field \*t\.OptBool, use t\.GetOptBool\(\) instead`)
	var _ bool = *t.GetEmbedded().OptBool                //@ diag(re`avoid direct access to proto field \*t\.GetEmbedded\(\)\.OptBool, use t\.GetEmbedded\(\).GetOptBool\(\) instead`)
	var _, _ bool = *t.OptBool, *t.GetEmbedded().OptBool //@ diag(re`avoid direct access to proto field \*t\.OptBool, use t\.GetOptBool\(\) instead`)//@ diag(re`avoid direct access to proto field \*t\.GetEmbedded\(\)\.OptBool, use t\.GetEmbedded\(\).GetOptBool\(\) instead`)

	// Valid

	var _ bool = false
	var _ bool
	var _ *bool
	var _ *bool = t.OptBool
	var _ *bool = t.GetEmbedded().OptBool
	var _, _ *bool = t.OptBool, t.GetEmbedded().OptBool
}
