package main

import (
	"net/http"
	"os/exec"
)

func handler(r *http.Request) {
	filename := r.URL.Query().Get("file")
	cmd := exec.Command("cat", filename) //@ diag("G204: Subprocess launched with variable"), diag("G702: Command injection via taint analysis: os/exec.Command")
	cmd.Run()                            //@ diag("G104: Errors unhandled")
}
