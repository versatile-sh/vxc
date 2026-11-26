package errchkjsonset

import "encoding/json"

type unexported struct{ a int }

func A() {
	b, err := json.Marshal("safe") // want "Error return value of `encoding/json.Marshal` is checked but passed argument is safe"
	_, _ = b, err
	_, _ = json.Marshal("safe")
	_, _ = json.Marshal(unexported{}) // want "Error argument passed to `encoding/json.Marshal` does not contain any exported field" "Error return value of `encoding/json.Marshal` is not checked: struct does not export any field"
}
