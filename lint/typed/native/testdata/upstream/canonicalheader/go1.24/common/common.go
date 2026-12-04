package common

import (
	"net/http"
)

const constTestHeader = "testHeaderValue"

func p() {
	v := http.Header{}
	v.Get(constTestHeader) //@ diag(re`use "Testheadervalue" instead of "testHeaderValue"`)

	v.Get("Test-HEader")           //@ diag(re`use "Test-Header" instead of "Test-HEader"`)
	v.Set("Test-HEader", "value")  //@ diag(re`use "Test-Header" instead of "Test-HEader"`)
	v.Add("Test-HEader", "value")  //@ diag(re`use "Test-Header" instead of "Test-HEader"`)
	v.Del("Test-HEader")           //@ diag(re`use "Test-Header" instead of "Test-HEader"`)
	v.Values("Test-HEader")        //@ diag(re`use "Test-Header" instead of "Test-HEader"`)
	v.Values(`Raw-STRING-Literal`) //@ diag(re`use "Raw-String-Literal" instead of "Raw-STRING-Literal"`)

	v.Set("Test-Header", "value")
	v.Add("Test-Header", "value")
	v.Del("Test-Header")
	v.Values("Test-Header")

	var someString = ""
	v.Get(someString)

	v.Write(nil)
	v.Clone()
	v.WriteSubset(nil, nil)
}
