//go:build linux && (amd64 || arm64)

package spawntrace

import (
	"cmp"
	"encoding/binary"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"

	"github.com/versatile-sh/vxc/kit/proc"
)

const (
	noDir      = -1
	noFlags    = -1
	atFDCWD    = -100
	grace      = 5 * time.Second
	drainTick  = time.Millisecond
	handshake  = 10 * time.Second
	execTries  = 5000
	cldExited  = 1
	cldKilled  = 2
	cldDumped  = 3
	cldTrapped = 4
	maxPath    = 4096
	chunk      = 512
	modePtrace = 1
	modeNotify = 2
	ptraceOpts = unix.PTRACE_O_TRACESECCOMP | unix.PTRACE_O_TRACEFORK | unix.PTRACE_O_TRACEVFORK | unix.PTRACE_O_TRACECLONE | unix.PTRACE_O_TRACEEXEC | unix.PTRACE_O_EXITKILL
)

type call struct {
	op    string
	path  int
	dirfd int
	flags int
}

type regs [64]uint64

type remoteIov struct {
	base uintptr
	size uintptr
}

type result struct {
	reads    []Read
	complete bool
}

var (
	armed      atomic.Bool
	disabled   atomic.Bool
	ptraceOnly atomic.Bool
)

// Serve runs first in main and in TestMain: it becomes the launcher of a traced command when Run started this process
// for that, and otherwise arms Run for this process.
func Serve(args []string) {
	if len(args) > 2 && args[1] == launchArg {
		os.Exit(launch(args[2:]))
	}
	armed.Store(true)
}

// Run runs cmd and returns what it and every process it starts read under the directories roots, and cmd's wait error;
// ErrUnsupported means cmd did not run, and a Trace that is not Complete lost a read and must not key anything.
func Run(cmd *exec.Cmd, roots []string) (Trace, error) {
	return RunObserved(cmd, roots, nil)
}

// RunObserved is Run that calls exited with the command's pid once it has exited and before it is waited for.
func RunObserved(cmd *exec.Cmd, roots []string, exited func(pid int)) (Trace, error) {
	self, err := os.Executable()
	if err != nil || !armed.Load() || disabled.Load() {
		return Trace{}, ErrUnsupported
	}
	goR, goW, err := os.Pipe()
	if err != nil {
		return Trace{}, ErrUnsupported
	}
	ackR, ackW, err := os.Pipe()
	if err != nil {
		goR.Close()
		goW.Close()
		return Trace{}, ErrUnsupported
	}
	argv := cmd.Args
	if len(argv) == 0 {
		argv = []string{cmd.Path}
	}
	cmd.Args = slices.Concat([]string{self, launchArg, cmd.Path}, argv)
	cmd.Path = self
	cmd.ExtraFiles = []*os.File{goR, ackW}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	release, err := proc.Start(cmd)
	goR.Close()
	ackW.Close()
	if err != nil {
		goW.Close()
		ackR.Close()
		return Trace{}, ErrUnsupported
	}
	defer release()
	defer ackR.Close()
	pid := cmd.Process.Pid
	abort := func() (Trace, error) {
		goW.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		disabled.Store(true)
		return Trace{}, ErrUnsupported
	}
	var tidb [4]byte
	if !readFull(ackR, tidb[:]) {
		return abort()
	}
	done := make(chan result, 1)
	rootGone := make(chan struct{})
	if notifying() {
		if !notified(pid, goW, ackR, roots, rootGone, done) {
			return abort()
		}
	} else {
		attached := make(chan error, 1)
		go trace(pid, int(binary.LittleEndian.Uint32(tidb[:])), roots, attached, rootGone, done)
		if err := <-attached; err != nil {
			<-done
			return abort()
		}
		_, werr := goW.Write([]byte{modePtrace})
		goW.Close()
		var ack [1]byte
		if werr != nil || !readFull(ackR, ack[:]) {
			_ = cmd.Process.Kill()
			<-done
			return abort()
		}
	}
	<-rootGone
	if exited != nil {
		exited(pid)
	}
	runErr := cmd.Wait()
	res := <-done
	return Trace{Reads: res.reads, Complete: res.complete}, runErr
}

func readFull(f *os.File, b []byte) bool {
	stop := time.AfterFunc(handshake, func() { _ = f.SetReadDeadline(time.Unix(1, 0)) })
	defer stop.Stop()
	n := 0
	for n < len(b) {
		m, err := f.Read(b[n:])
		n += m
		if err != nil {
			return false
		}
	}
	return true
}

func launch(args []string) int {
	runtime.LockOSThread()
	var tid [4]byte
	binary.LittleEndian.PutUint32(tid[:], uint32(syscall.Gettid()))
	if _, err := syscall.Write(4, tid[:]); err != nil {
		return 125
	}
	var b [1]byte
	for {
		n, err := syscall.Read(3, b[:])
		if err == syscall.EINTR {
			continue
		}
		if n != 1 || err != nil {
			return 125
		}
		break
	}
	syscall.Close(3)
	listener, err := installFilter(b[0] == modeNotify)
	if err != nil {
		return 125
	}
	syscall.CloseOnExec(4)
	ack := b[:]
	if b[0] == modeNotify {
		ack = binary.LittleEndian.AppendUint32(nil, uint32(listener))
	}
	if _, err := syscall.Write(4, ack); err != nil {
		return 125
	}
	for range execTries {
		if err = syscall.Exec(args[0], args[1:], syscall.Environ()); err != syscall.ETXTBSY {
			break
		}
		time.Sleep(time.Millisecond)
	}
	fmt.Fprintf(os.Stderr, "spawntrace: exec %s: %v\n", args[0], err)
	return 127
}

func installFilter(notify bool) (int, error) {
	action, flags := uint32(unix.SECCOMP_RET_TRACE), uintptr(0)
	if notify {
		action, flags = unix.SECCOMP_RET_USER_NOTIF, unix.SECCOMP_FILTER_FLAG_NEW_LISTENER
	}
	prog := buildFilter(action)
	if err := unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); err != nil {
		return -1, err
	}
	fp := unix.SockFprog{Len: uint16(len(prog)), Filter: &prog[0]}
	fd, _, e := unix.Syscall(unix.SYS_SECCOMP, unix.SECCOMP_SET_MODE_FILTER, flags, uintptr(unsafe.Pointer(&fp)))
	runtime.KeepAlive(prog)
	if e != 0 {
		return -1, e
	}
	return int(fd), nil
}

func buildFilter(action uint32) []unix.SockFilter {
	nrs := slices.Sorted(maps.Keys(calls))
	load := func(off uint32) unix.SockFilter {
		return unix.SockFilter{Code: unix.BPF_LD | unix.BPF_W | unix.BPF_ABS, K: off}
	}
	ret := func(v uint32) unix.SockFilter { return unix.SockFilter{Code: unix.BPF_RET | unix.BPF_K, K: v} }
	f := []unix.SockFilter{
		load(4),
		{Code: unix.BPF_JMP | unix.BPF_JEQ | unix.BPF_K, Jt: 1, K: auditArch},
		ret(action),
		load(0),
	}
	for i, nr := range nrs {
		f = append(f, unix.SockFilter{Code: unix.BPF_JMP | unix.BPF_JEQ | unix.BPF_K, Jt: uint8(len(nrs) - i), K: uint32(nr)})
	}
	return append(f, ret(unix.SECCOMP_RET_ALLOW), ret(action))
}

type tracer struct {
	roots    []string
	reads    map[Read]struct{}
	complete bool
	scratch  [chunk]byte
	page     uintptr
	live     map[int]struct{}
}

func trace(pid, tid int, roots []string, attached chan<- error, rootGone chan<- struct{}, done chan<- result) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if _, _, e := unix.Syscall6(unix.SYS_PTRACE, unix.PTRACE_SEIZE, uintptr(tid), 0, ptraceOpts, 0, 0); e != 0 {
		attached <- e
		close(rootGone)
		done <- result{}
		return
	}
	attached <- nil
	t := &tracer{roots: roots, reads: map[Read]struct{}{}, complete: true, page: uintptr(os.Getpagesize()), live: map[int]struct{}{}}
	t.serve(pid, tid)
	delete(t.live, pid)
	delete(t.live, tid)
	close(rootGone)
	t.drain()
	t.reap()
	done <- t.result()
}

func (t *tracer) serve(pid, tid int) {
	for {
		p, code, err := peek(unix.P_ALL, 0, 0)
		switch {
		case errors.Is(err, unix.EINTR):
			continue
		case errors.Is(err, unix.ECHILD):
			return
		case err != nil:
			t.fail(pid)
			return
		}
		if t.foreign(p, code, pid, tid) {
			done, moved := t.pollKnown(pid, tid)
			if done {
				return
			}
			if !moved {
				time.Sleep(drainTick)
			}
			continue
		}
		if t.event(p, code, pid, tid) {
			return
		}
	}
}

func (t *tracer) foreign(p int, code int32, pid, tid int) bool {
	_, known := t.live[p]
	return !known && p != pid && p != tid && code != cldTrapped && !tracedHere(p)
}

func tracedHere(p int) bool {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(p) + "/status")
	if err != nil {
		return false
	}
	_, rest, ok := strings.Cut(string(b), "\nTracerPid:")
	if !ok {
		return false
	}
	field, _, _ := strings.Cut(rest, "\n")
	return strings.TrimSpace(field) == strconv.Itoa(unix.Gettid())
}

func (t *tracer) pollKnown(pid, tid int) (done, moved bool) {
	for _, x := range []int{pid, tid} {
		if p, code, err := peek(unix.P_PID, x, unix.WNOHANG); err == nil && p != 0 {
			return t.event(p, code, pid, tid), true
		}
	}
	for x := range t.live {
		p, code, err := peek(unix.P_PID, x, unix.WNOHANG)
		switch {
		case errors.Is(err, unix.ECHILD):
			delete(t.live, x)
			continue
		case err != nil || p == 0:
			continue
		}
		return t.event(p, code, pid, tid), true
	}
	return false, false
}

func (t *tracer) event(p int, code int32, pid, tid int) bool {
	exited := code == cldExited || code == cldKilled || code == cldDumped
	if exited && (p == pid || p == tid) {
		return true
	}
	var ws unix.WaitStatus
	for {
		_, err := unix.Wait4(p, &ws, unix.WALL, nil)
		if err == nil {
			break
		}
		if err != unix.EINTR {
			t.fail(pid)
			return true
		}
	}
	t.handle(p, ws)
	return false
}

func (t *tracer) fail(pid int) {
	t.complete = false
	_ = unix.Kill(pid, unix.SIGKILL)
}

func (t *tracer) drain() {
	for range grace / drainTick {
		if len(t.live) == 0 {
			return
		}
		for p := range t.live {
			var ws unix.WaitStatus
			switch wpid, err := unix.Wait4(p, &ws, unix.WALL|unix.WNOHANG, nil); {
			case errors.Is(err, unix.ECHILD):
				delete(t.live, p)
			case err == nil && wpid == p:
				t.handle(p, ws)
			}
		}
		time.Sleep(drainTick)
	}
	t.complete = t.complete && len(t.live) == 0
}

func (t *tracer) reap() {
	for p := range t.live {
		_ = unix.Kill(p, unix.SIGKILL)
		var ws unix.WaitStatus
		for {
			if _, err := unix.Wait4(p, &ws, unix.WALL, nil); !errors.Is(err, unix.EINTR) {
				break
			}
		}
		delete(t.live, p)
	}
}

func peek(idtype, id, flags int) (pid int, code int32, err error) {
	var si [128]byte
	_, _, e := unix.Syscall6(unix.SYS_WAITID, uintptr(idtype), uintptr(id), uintptr(unsafe.Pointer(&si[0])), uintptr(unix.WEXITED|unix.WSTOPPED|unix.WNOWAIT|unix.WALL|unix.WNOTHREAD|flags), 0, 0)
	if e != 0 {
		return 0, 0, e
	}
	return int(int32(binary.LittleEndian.Uint32(si[16:]))), int32(binary.LittleEndian.Uint32(si[8:])), nil
}

func (t *tracer) handle(pid int, ws unix.WaitStatus) {
	switch {
	case ws.Exited() || ws.Signaled():
		delete(t.live, pid)
	case ws.Stopped():
		t.live[pid] = struct{}{}
		t.stopped(pid, ws)
	}
}

func (t *tracer) result() result {
	reads := slices.SortedFunc(maps.Keys(t.reads), func(a, b Read) int {
		return cmp.Or(strings.Compare(a.Op, b.Op), strings.Compare(a.Path, b.Path))
	})
	return result{reads: reads, complete: t.complete}
}

func (t *tracer) stopped(pid int, ws unix.WaitStatus) {
	sig := int(ws.StopSignal())
	switch int(uint32(ws) >> 16) {
	case unix.PTRACE_EVENT_SECCOMP:
		t.syscall(pid)
		_ = unix.PtraceCont(pid, 0)
	case unix.PTRACE_EVENT_FORK, unix.PTRACE_EVENT_VFORK, unix.PTRACE_EVENT_CLONE:
		if child, err := unix.PtraceGetEventMsg(pid); err == nil {
			t.live[int(child)] = struct{}{}
		}
		_ = unix.PtraceCont(pid, 0)
	case unix.PTRACE_EVENT_STOP:
		if sig == int(unix.SIGTRAP) {
			_ = unix.PtraceCont(pid, 0)
			return
		}
		_, _, _ = unix.Syscall6(unix.SYS_PTRACE, unix.PTRACE_LISTEN, uintptr(pid), 0, 0, 0, 0)
	case 0:
		_ = unix.PtraceCont(pid, sig)
	default:
		_ = unix.PtraceCont(pid, 0)
	}
}

func (t *tracer) syscall(pid int) {
	var r regs
	iov := unix.Iovec{Base: (*byte)(unsafe.Pointer(&r)), Len: uint64(unsafe.Sizeof(r))}
	if _, _, e := unix.Syscall6(unix.SYS_PTRACE, unix.PTRACE_GETREGSET, uintptr(pid), unix.NT_PRSTATUS, uintptr(unsafe.Pointer(&iov)), 0, 0); e != 0 {
		t.complete = false
		return
	}
	nr, a := decode(&r)
	read, found, lost := t.observe(pid, nr, a)
	t.complete = t.complete && !lost
	if found {
		t.reads[read] = struct{}{}
	}
}

func (t *tracer) observe(pid int, nr uint64, a [5]uint64) (read Read, found, lost bool) {
	c, ok := calls[nr]
	if !ok {
		return Read{}, false, true
	}
	if c.flags != noFlags && a[c.flags]&unix.O_ACCMODE == unix.O_WRONLY {
		return Read{}, false, false
	}
	p, ok, lost := t.readString(pid, uintptr(a[c.path]))
	if !ok || p == "" {
		return Read{}, false, lost
	}
	dirfd := atFDCWD
	if c.dirfd != noDir {
		dirfd = int(int32(a[c.dirfd]))
	}
	abs, ok := resolve(pid, dirfd, p)
	if !ok {
		return Read{}, false, false
	}
	for _, root := range t.roots {
		if abs == root || strings.HasPrefix(abs, root+"/") {
			return Read{Op: c.op, Path: abs}, true, false
		}
	}
	return Read{}, false, false
}

func resolve(pid, dirfd int, p string) (string, bool) {
	if p[0] != '/' {
		link := "/proc/" + strconv.Itoa(pid) + "/cwd"
		if dirfd != atFDCWD {
			link = "/proc/" + strconv.Itoa(pid) + "/fd/" + strconv.Itoa(dirfd)
		}
		base, err := os.Readlink(link)
		if err != nil {
			return "", false
		}
		p = base + "/" + p
	}
	return filepath.Clean(p), true
}

func (t *tracer) readString(pid int, addr uintptr) (s string, ok, lost bool) {
	var out []byte
	for len(out) < maxPath {
		n := min(uintptr(chunk), t.page-addr%t.page)
		local := unix.Iovec{Base: &t.scratch[0], Len: uint64(n)}
		remote := remoteIov{base: addr, size: n}
		got, _, e := unix.Syscall6(unix.SYS_PROCESS_VM_READV, uintptr(pid), uintptr(unsafe.Pointer(&local)), 1, uintptr(unsafe.Pointer(&remote)), 1, 0)
		if e != 0 {
			return "", false, e != unix.EFAULT
		}
		b := t.scratch[:got]
		if i := slices.Index(b, 0); i >= 0 {
			return string(append(out, b[:i]...)), true, false
		}
		out = append(out, b...)
		addr += got
	}
	return "", false, false
}
