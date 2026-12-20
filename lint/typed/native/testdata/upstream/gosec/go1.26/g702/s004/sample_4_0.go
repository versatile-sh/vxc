package main

import (
	"net/http"
	"os/exec"
)

func contextAndTaintedArg(r *http.Request) {
	// Unsafe - user-controlled argument
	ref := r.URL.Query().Get("ref")
	exec.CommandContext(r.Context(), "git", "checkout", ref).Run() //@ diag("G104: Errors unhandled"), diag("G204: Subprocess launched with variable"), diag("G702: Command injection via taint analysis: os/exec.CommandContext")
}
