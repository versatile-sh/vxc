package app

import "time"

func noNote(error) string { return "" }

// ShortenKill sets the grace before a test binary past its timeout is quit and before it is killed, and returns the restore.
func ShortenKill(quit, kill time.Duration) func() {
	q, k := quitGrace, killGrace
	quitGrace, killGrace = quit, kill
	return func() { quitGrace, killGrace = q, k }
}

var ToolchainVetSet = toolchainVetSet

func IdleMachine(t interface{ Cleanup(func()) }) {
	before := readStat
	readStat = func() string { return "cpu 1\ncpu0 1\nprocs_running 1\nprocs_blocked 0\n" }
	t.Cleanup(func() { readStat = before })
}
