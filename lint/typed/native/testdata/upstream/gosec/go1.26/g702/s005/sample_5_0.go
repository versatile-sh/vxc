package main

import (
	"net/http"
	"os/exec"
)

func contextAndTaintedName(r *http.Request) {
	// Unsafe - user-controlled command name
	bin := r.URL.Query().Get("bin")
	exec.CommandContext(r.Context(), bin, "--version").Run() //@ diag("G104: Errors unhandled"), diag("G204: Subprocess launched with variable"), diag("G702: Command injection via taint analysis: os/exec.CommandContext")
}
