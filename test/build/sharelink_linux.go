package build

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"

	"golang.org/x/sys/unix"

	"github.com/versatile-sh/vxc/test/recovery"
)

const linkedMark = "\x00linked"

var errNoServer = errors.New("the sharing linker did not start")

type linkProcess struct {
	mu      sync.Mutex
	control *net.UnixConn
	cmd     *exec.Cmd
	reaped  bool
	ended   chan struct{}
}

func startLinkProcess(ctx context.Context, linker string, env []string) (*linkProcess, error) {
	mine, theirs, err := socketPair(syscall.SOCK_SEQPACKET)
	if err != nil {
		return nil, err
	}
	defer theirs.Close()
	cmd := exec.CommandContext(context.WithoutCancel(ctx), linker, "-vxserve")
	cmd.Env, cmd.ExtraFiles, cmd.SysProcAttr = env, []*os.File{theirs}, &syscall.SysProcAttr{Setpgid: true}
	if err := Below(cmd, cmd.Start); err != nil {
		_ = mine.Close()
		return nil, err
	}
	p := &linkProcess{control: mine, cmd: cmd, ended: make(chan struct{})}
	recovery.Go(ctx, p.follow)
	return p, nil
}

func (p *linkProcess) follow() {
	defer close(p.ended)
	for errors.Is(unix.Waitid(unix.P_PID, p.cmd.Process.Pid, nil, unix.WEXITED|unix.WNOWAIT, nil), unix.EINTR) {
	}
	p.kill()
	p.mu.Lock()
	defer p.mu.Unlock()
	p.reaped = true
	_ = p.cmd.Wait()
}

func (p *linkProcess) kill() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.reaped {
		_ = syscall.Kill(-p.cmd.Process.Pid, syscall.SIGKILL)
	}
}

func socketPair(kind int) (*net.UnixConn, *os.File, error) {
	fds, err := syscall.Socketpair(syscall.AF_UNIX, kind|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, nil, err
	}
	mine, theirs := os.NewFile(uintptr(fds[0]), "links"), os.NewFile(uintptr(fds[1]), "links")
	defer mine.Close()
	c, err := net.FileConn(mine)
	if err != nil {
		return nil, nil, errors.Join(err, theirs.Close())
	}
	u, ok := c.(*net.UnixConn)
	if !ok {
		return nil, nil, errors.Join(errNoServer, c.Close(), theirs.Close())
	}
	return u, theirs, nil
}

func (p *linkProcess) close() {
	_ = p.control.Close()
	p.kill()
	<-p.ended
}

func (p *linkProcess) link(ctx context.Context, dir string, args []string) error {
	if p == nil {
		return errNoServer
	}
	job, err := json.Marshal(struct {
		Args []string
		Dir  string
	}{args, dir})
	if err != nil {
		return err
	}
	conn, theirs, err := socketPair(syscall.SOCK_STREAM)
	if err != nil {
		return err
	}
	defer conn.Close()
	p.mu.Lock()
	_, _, err = p.control.WriteMsgUnix([]byte{1}, syscall.UnixRights(int(theirs.Fd())), nil)
	p.mu.Unlock()
	_ = theirs.Close()
	if err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() {
		defer recovery.Catch(ctx)
		p.kill()
		_ = conn.Close()
	})
	defer stop()
	if _, err := conn.Write(job); err != nil {
		return err
	}
	if err := conn.CloseWrite(); err != nil {
		return err
	}
	var said bytes.Buffer
	buf := make([]byte, 4096)
	for {
		n, err := conn.Read(buf)
		said.Write(buf[:n])
		if said.String() == linkedMark {
			return nil
		}
		if err == nil {
			continue
		}
		if !errors.Is(err, io.EOF) {
			return err
		}
		return fmt.Errorf("the sharing linker said %q", strings.TrimSpace(said.String()))
	}
}
