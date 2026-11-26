// Package a holds misspellings in the shapes the redaction of the upstream check treats differently.
package a

// F is definately wrong, and it occured twice; seperate it.
func F() string {
	return "recieve the acommodate"
}

// The words that a program writes are not prose: see https://example.com/recieve and /usr/occured/path.
const URL = "https://example.com/occured?x=teh recievehttp://x.y"

// Print formats: "\nrecieve" and a mail address a@b.com'seperate.
func Print() string { return "\nseperate \\x41occured" }

// Cases: RECIEVE Recieve recieve rEcieve selected objects direct p0enis co-incided.
var Cases = []string{"Teh", "TEH", "teh", "colour", "behaviour"}
