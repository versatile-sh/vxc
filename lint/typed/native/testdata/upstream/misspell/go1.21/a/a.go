// Package a holds misspellings in the shapes of the test data of github.com/golangci/misspell.
package a

// F is definately wrong. //@ diag("misspelling of `definitely`")
func F() string {
	return "recieve it" //@ diag("misspelling of `receive`")
}

// Words that are not prose: see https://example.com/recieve and /usr/occured/path.
const URL = "https://example.com/occured?x=1"

// Print formats: "\nseperate". //@ diag("misspelling of `separate`")
func Print() string { return "x" }

// Cases: RECIEVE Recieve. //@ diag("misspelling of `RECEIVE`"), diag("misspelling of `Receive`")
var Cases = []string{"Teh"} //@ diag("misspelling of `The`")

// Right is definitely correct and separate.
func Right() string { return "receive" }
