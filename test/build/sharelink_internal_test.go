//go:build linux

package build

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/linktool"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == "-vxserve" {
		serveLinks(os.Getenv("FAKE_LINKER"))
	}
	os.Exit(m.Run())
}

func serveLinks(how string) {
	for {
		oob := make([]byte, syscall.CmsgSpace(4))
		n, oobn, _, _, err := syscall.Recvmsg(3, make([]byte, 1), oob, 0)
		if err != nil || n == 0 || how == "dies" {
			os.Exit(0)
		}
		msgs, _ := syscall.ParseSocketControlMessage(oob[:oobn])
		fds, _ := syscall.ParseUnixRights(&msgs[0])
		f := os.NewFile(uintptr(fds[0]), "job")
		conn, _ := net.FileConn(f)
		_ = f.Close()
		b, _ := io.ReadAll(conn)
		var job struct{ Args []string }
		_ = json.Unmarshal(b, &job)
		body := []byte(how)
		if how == "its priority" {
			raw, _ := syscall.Getpriority(syscall.PRIO_PROCESS, 0)
			body = []byte(strconv.Itoa(kernelNice0 - raw))
		}
		_ = os.WriteFile(job.Args[slices.Index(job.Args, "-o")+1], body, 0o600)
		switch how {
		case "complains":
			_, _ = conn.Write([]byte("undefined: x"))
		case "runs a tool":
			tool := exec.Command("sleep", "1000")
			_ = tool.Start()
			_ = os.WriteFile(os.Getenv("FAKE_PIDS"), fmt.Appendf(nil, "%d %d\n", os.Getpid(), tool.Process.Pid), 0o600)
			_ = tool.Wait()
		case "is killed":
			_ = syscall.Kill(os.Getpid(), syscall.SIGKILL)
		default:
			_, _ = conn.Write([]byte(linkedMark))
		}
		_ = conn.Close()
	}
}

func sharedLink(t *testing.T, s *SharedLinks, how string, args ...string) (binary string, stock int) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	s.Linker = func(linktool.Toolchain) string { return exe }
	dir := t.TempDir()
	out := filepath.Join(dir, "x.test")
	in := linkInput{pkg: "x", plain: true, args: args, env: []string{"FAKE_LINKER=" + how}}
	err = s.link(t.Context(), in, dir, filepath.Join(dir, "cfg"), filepath.Join(dir, "main.a"), out, func() error {
		stock++
		return os.WriteFile(out, []byte("stock"), 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "*.shared")); len(left) > 0 {
		t.Errorf("left %v", left)
	}
	return string(b), stock
}

func TestASharedLinkReplacesTheStockOne(t *testing.T) {
	s := &SharedLinks{}
	defer s.Close()
	for range 2 {
		if got, stock := sharedLink(t, s, "links", "-s", "-w", "-X", "testing.testBinary=1"); got != "links" || stock != 0 {
			t.Errorf("got a binary of %q after %d stock links", got, stock)
		}
	}
	if len(s.servers) != 1 {
		t.Errorf("%d servers for two links", len(s.servers))
	}
}

func TestSharedLinksRunBelowTheTests(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), "nice").Output()
	if err != nil {
		t.Fatal(err)
	}
	own, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		t.Fatal(err)
	}
	s := &SharedLinks{}
	defer s.Close()
	got, stock := sharedLink(t, s, "its priority", "-s")
	if want := strconv.Itoa(min(lowestNice, own+belowTests)); strings.TrimSpace(got) != want || stock != 0 {
		t.Errorf("linked at %q after %d stock links, the tests run at %d, want %s", got, stock, own, want)
	}
}

func TestTheStockLinkerMakesWhatTheSharingOneDoesNotFinish(t *testing.T) {
	for _, how := range []string{"dies", "complains", "is killed"} {
		s := &SharedLinks{}
		for i := range shareFailures + 1 {
			if got, stock := sharedLink(t, s, how, "-s"); got != "stock" || stock != 1 {
				t.Errorf("%s, link %d: got a binary of %q after %d stock links", how, i, got, stock)
			}
		}
		if s.failed != shareFailures {
			t.Errorf("%s: tried %d times", how, s.failed)
		}
		s.Close()
	}
}

func TestFlagsThatAreNotKnownGoToTheStockLinker(t *testing.T) {
	s := &SharedLinks{}
	defer s.Close()
	for _, arg := range []string{"-race", "-linkmode=external", "-buildid=x", "-X"} {
		if got, _ := sharedLink(t, s, "links", arg); got != "stock" {
			t.Errorf("%s: got a binary of %q", arg, got)
		}
	}
}

func TestACheckedLinkThatDiffersTurnsSharingOffAndKeepsTheStockBinary(t *testing.T) {
	var said []string
	s := &SharedLinks{Check: true, Log: func(_, what string) { said = append(said, what) }}
	defer s.Close()
	if got, _ := sharedLink(t, s, "links"); got != "stock" {
		t.Errorf("got a binary of %q", got)
	}
	if got, _ := sharedLink(t, s, "links"); got != "stock" || !strings.Contains(said[0], "DIFFERENT") || !strings.HasPrefix(said[1], "stock linker") {
		t.Errorf("got %q, said %q", got, said)
	}
}

func linkWithTool(ctx context.Context, t *testing.T, s *SharedLinks) (pids func() (server, tool int), binary string, done chan error) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	s.Linker = func(linktool.Toolchain) string { return exe }
	dir := t.TempDir()
	file, binary := filepath.Join(dir, "pids"), filepath.Join(dir, "x.test")
	done = make(chan error, 1)
	go func() {
		in := linkInput{pkg: "x", plain: true, env: []string{"FAKE_LINKER=runs a tool", "FAKE_PIDS=" + file, "PATH=" + os.Getenv("PATH")}}
		done <- s.link(ctx, in, dir, "cfg", "main.a", binary, func() error { return os.WriteFile(binary, []byte("stock"), 0o600) })
	}()
	return func() (server, tool int) {
		for range 1000 {
			if b, err := os.ReadFile(file); err == nil && strings.HasSuffix(string(b), "\n") {
				_, _ = fmt.Sscan(string(b), &server, &tool)
				return server, tool
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("the link did not start")
		return 0, 0
	}, binary, done
}

func running(pid int) bool {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return false
	}
	_, rest, _ := strings.Cut(string(b), ") ")
	return !strings.HasPrefix(rest, "Z")
}

func nothingRuns(t *testing.T, pids ...int) {
	t.Helper()
	for range 500 {
		if !slices.ContainsFunc(pids, running) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Errorf("still running, some of %v", pids)
}

func TestAKilledServerTakesItsToolsAlongAndTheStockLinkerDoesTheLink(t *testing.T) {
	s := &SharedLinks{}
	defer s.Close()
	pids, binary, done := linkWithTool(t.Context(), t, s)
	server, tool := pids()
	if err := syscall.Kill(server, syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	nothingRuns(t, server, tool)
	if b, err := os.ReadFile(binary); err != nil || string(b) != "stock" {
		t.Errorf("got a binary of %q, %v", b, err)
	}
	if _, err := os.Stat(binary + ".shared"); err == nil {
		t.Error("the unfinished binary stayed")
	}
}

func TestAnInterruptedRunLeavesNoProcessAndNoBinary(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	s := &SharedLinks{}
	pids, binary, done := linkWithTool(ctx, t, s)
	server, tool := pids()
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
	s.Close()
	nothingRuns(t, server, tool)
	if left, _ := filepath.Glob(binary + "*"); len(left) > 0 {
		t.Errorf("left %v", left)
	}
}
