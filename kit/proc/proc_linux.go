package proc

import (
	"bytes"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

func tie(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Pdeathsig = syscall.SIGKILL
}

func raise(sig os.Signal) { _ = syscall.Kill(os.Getpid(), sig.(syscall.Signal)) }

func killDescendants(pid int) {
	_ = syscall.Kill(pid, syscall.SIGSTOP)
	frozen := map[int]bool{}
	for fresh := true; fresh; {
		fresh = false
		for _, k := range descendants(pid) {
			if !frozen[k] {
				frozen[k], fresh = true, true
				_ = syscall.Kill(k, syscall.SIGSTOP)
			}
		}
	}
	for k := range frozen {
		_ = syscall.Kill(k, syscall.SIGKILL)
	}
}

func descendants(root int) []int {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	parent := map[int]int{}
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		b, err := os.ReadFile("/proc/" + e.Name() + "/stat")
		if err != nil {
			continue
		}
		fields := strings.Fields(string(b[bytes.LastIndexByte(b, ')')+1:]))
		if len(fields) < 2 {
			continue
		}
		if ppid, err := strconv.Atoi(fields[1]); err == nil {
			parent[pid] = ppid
		}
	}
	var out []int
	frontier := map[int]bool{root: true}
	for len(frontier) > 0 {
		next := map[int]bool{}
		for pid, ppid := range parent {
			if frontier[ppid] && pid != root {
				out = append(out, pid)
				next[pid] = true
			}
		}
		frontier = next
	}
	return out
}
