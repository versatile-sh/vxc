package shapes

import (
	"context"
	"os/exec"
	ex "os/exec"

	fake "example.com/exec"
)

const shell = "ls -l"

type name string

func shapes(ctx context.Context, s string) {
	exec.Command("ls -l")
	exec.Command(("ls -l"))
	exec.Command(shell)
	exec.Command("ls" + " -l")
	exec.Command("ls")
	exec.Command("/bin/ls -l")
	exec.Command(`C:\Program Files\x.exe`)
	exec.Command("ls -l", "x")
	exec.Command(" ")
	exec.Command("a\tb")
	exec.Command(s)
	exec.Command(string(name("ls -l")))
	exec.Command(string("ls -l"))
	exec.CommandContext(ctx, "ls -l")
	(exec.Command)("ls -l")
	ex.Command("ls -l")
	fake.Command("ls -l")
	run := exec.Command
	run("ls -l")
	exec.Command(
		"ls -l",
	)
}
