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
	stat, free, available := readStat, freeKiB, memAvailableKiB
	readStat = func() string { return "cpu 1\ncpu0 1\nprocs_running 1\nprocs_blocked 0\n" }
	freeKiB = func() int64 { return 64 << 20 }
	memAvailableKiB = func() int64 { return 64 << 20 }
	t.Cleanup(func() { readStat, freeKiB, memAvailableKiB = stat, free, available })
}
