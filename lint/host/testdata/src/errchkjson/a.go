package errchkjson

import "encoding/json"

type unexported struct{ a int }

func A(m map[string]any, ch chan int) {
	b, err := json.Marshal("safe")
	_, _ = b, err
	_, _ = json.Marshal("safe")       // want "Error return value of `encoding/json.Marshal` is not checked$"
	_, _ = json.Marshal(m)            // want "Error return value of `encoding/json.Marshal` is not checked: unsafe type `any` found"
	_, _ = json.Marshal(ch)           // want "`encoding/json.Marshal` for unsupported type `chan int` found"
	_, _ = json.Marshal(unexported{}) // want "Error return value of `encoding/json.Marshal` is not checked$"
}
