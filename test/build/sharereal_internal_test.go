//go:build linux && amd64

package build

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/versatile-sh/vxc/test/linktool"
)

type realLinker struct {
	toolchain linktool.Toolchain
	path      string
}

func theRealLinker(t *testing.T) realLinker {
	t.Helper()
	out, err := exec.Command("go", "env", "GOROOT", "GOVERSION", "GOTOOLDIR").Output()
	if err != nil {
		t.Fatal(err)
	}
	v := strings.Split(strings.TrimSpace(string(out)), "\n")
	l := realLinker{toolchain: linktool.Toolchain{GOROOT: v[0], Version: v[1], Tools: v[2], Sharing: true}, path: os.Getenv("VXTEST_SHARING_LINKER")}
	if l.path != "" {
		return l
	}
	if l.path, err = linktool.Path(t.TempDir(), l.toolchain); err != nil {
		t.Fatal(err)
	}
	if err := linktool.Build(t.Context(), l.path, l.toolchain, os.Environ()); err != nil {
		t.Fatal(err)
	}
	return l
}

func realLink(t *testing.T, files map[string]string) (realLinker, []string) {
	t.Helper()
	if testing.Short() {
		t.Skip("builds a linker")
	}
	l, dir := theRealLinker(t), t.TempDir()
	files["go.mod"] = "module example.com/x\n\ngo 1.27\n"
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("go", "list", "-deps", "-export", "-f", "{{.ImportPath}}={{.Export}}", ".")
	cmd.Dir, cmd.Env = dir, append(os.Environ(), "GOWORK=off", "GOFLAGS=")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	var cfg bytes.Buffer
	mainA := ""
	for line := range strings.Lines(string(out)) {
		pkg, file, _ := strings.Cut(strings.TrimSpace(line), "=")
		if pkg == "example.com/x" {
			mainA = file
		} else if file != "" {
			fmt.Fprintf(&cfg, "packagefile %s=%s\n", pkg, file)
		}
	}
	name := filepath.Join(dir, "importcfg")
	if err := os.WriteFile(name, cfg.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return l, []string{"-importcfg", name, "-buildmode=exe", "-s", "-w", mainA}
}

func stockBinary(t *testing.T, l realLinker, args []string) []byte {
	t.Helper()
	out := filepath.Join(t.TempDir(), "stock")
	cmd := exec.Command(filepath.Join(l.toolchain.Tools, "link"), append([]string{"-o", out}, args...)...)
	cmd.Env = append(os.Environ(), "GOROOT="+l.toolchain.GOROOT)
	if msg, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("stock linker: %v: %s", err, msg)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

const callsC = "package main\n\n// int twice(int x) { return 2 * x; }\nimport \"C\"\n\nfunc main() { println(C.twice(21)) }\n"

func TestLinksThatRunTheCompilerSideBySideAllEndWithTheStockBytes(t *testing.T) {
	l, args := realLink(t, map[string]string{"main.go": callsC})
	want := stockBinary(t, l, args)
	p, err := startLinkProcess(t.Context(), l.path, append(os.Environ(), "GOROOT="+l.toolchain.GOROOT))
	if err != nil {
		t.Fatal(err)
	}
	defer p.close()
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	dir := t.TempDir()
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for i := range jobs {
				out := filepath.Join(dir, fmt.Sprint(i))
				if err := p.link(ctx, dir, append([]string{"-o", out}, args...)); err != nil {
					t.Errorf("link %d: %v", i, err)
				} else if got, err := os.ReadFile(out); err != nil || !bytes.Equal(got, want) {
					t.Errorf("link %d: other bytes than the stock linker, %v", i, err)
				}
			}
		})
	}
	for i := range 80 {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
}

func groupOf(server int) (pids []int) {
	entries, _ := os.ReadDir("/proc")
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || !running(pid) {
			continue
		}
		if group, err := syscall.Getpgid(pid); err == nil && group == server {
			pids = append(pids, pid)
		}
	}
	return pids
}

func TestTheLinksOfTheRealLinkerEndWhenItIsKilledOrTheRunIsInterrupted(t *testing.T) {
	l, args := realLink(t, map[string]string{"main.go": callsC})
	for name, end := range map[string]func(server int, cancel func()){
		"killed":      func(server int, _ func()) { _ = syscall.Kill(server, syscall.SIGKILL) },
		"interrupted": func(_ int, cancel func()) { cancel() },
	} {
		ctx, cancel := context.WithCancel(t.Context())
		p, err := startLinkProcess(t.Context(), l.path, append(os.Environ(), "GOROOT="+l.toolchain.GOROOT))
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		var wg sync.WaitGroup
		for i := range 8 {
			wg.Go(func() {
				for ctx.Err() == nil {
					if p.link(ctx, dir, append([]string{"-o", filepath.Join(dir, fmt.Sprint(i))}, args...)) != nil {
						return
					}
				}
			})
		}
		server := p.cmd.Process.Pid
		for range 1000 {
			if len(groupOf(server)) > 4 {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
		pids := groupOf(server)
		if len(pids) < 5 {
			t.Errorf("%s: only %d processes before the end", name, len(pids))
		}
		end(server, cancel)
		wg.Wait()
		p.close()
		cancel()
		nothingRuns(t, append(pids, groupOf(server)...)...)
	}
}

func TestALinkOfTheRealLinkerWithoutMemoryGoesToTheStockLinker(t *testing.T) {
	l, args := realLink(t, map[string]string{"main.go": "package main\n\nimport \"net/http\"\n\nfunc main() { println(http.StatusOK) }\n"})
	var said []string
	s := &SharedLinks{Linker: func(linktool.Toolchain) string { return l.path }, Log: func(_, what string) { said = append(said, what) }}
	defer s.Close()
	dir := t.TempDir()
	in := linkInput{pkg: "x", plain: true, args: args[2 : len(args)-1], env: append(os.Environ(), "GOROOT="+l.toolchain.GOROOT)}
	link := func() (stock int) {
		err := s.link(t.Context(), in, dir, args[1], args[len(args)-1], filepath.Join(dir, "x"), func() error {
			stock++
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return stock
	}
	if link() != 0 {
		t.Fatalf("the server did not make the first link: %q", said)
	}
	for _, v := range s.servers {
		stat, err := os.ReadFile(fmt.Sprintf("/proc/%d/statm", v.proc.cmd.Process.Pid))
		if err != nil {
			t.Fatal(err)
		}
		var pages uint64
		_, _ = fmt.Sscan(string(stat), &pages)
		limit := unix.Rlimit{Cur: pages*4096 + 1<<20, Max: pages*4096 + 1<<20}
		if err := unix.Prlimit(v.proc.cmd.Process.Pid, unix.RLIMIT_AS, &limit, nil); err != nil {
			t.Fatal(err)
		}
	}
	if link() != 1 {
		t.Errorf("without memory the stock linker did not make the link: %q", said)
	}
	if _, err := os.Stat(filepath.Join(dir, "x.shared")); err == nil {
		t.Error("the unfinished binary stayed")
	}
}
