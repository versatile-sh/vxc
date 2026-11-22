package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/lint/typed"
)

type reply struct {
	Outcome typedOutcome
	Err     string
}

func analyzerNames(as []typed.Analyzer) []string {
	out := make([]string, len(as))
	for i, a := range as {
		out[i] = a.Name
	}
	return out
}

// startTyped runs the typed tier while the syntax tier lints and returns the wait for its outcome; the daemon's warning
// reaches errOut only then, so the output keeps its order.
func startTyped(r typedRequest, daemon bool, errOut io.Writer) func() (typedOutcome, error) {
	var warn bytes.Buffer
	run := runLocal
	if daemon {
		run = runInDaemon(&warn)
	}
	done := make(chan struct{})
	var out typedOutcome
	var err error
	go func() {
		defer close(done)
		out, err = run(r)
	}()
	return func() (typedOutcome, error) {
		<-done
		_, _ = io.Copy(errOut, &warn)
		return out, err
	}
}

func runLocal(r typedRequest) (typedOutcome, error) {
	return runTyped(context.Background(), r, daemonState{})
}

func runInDaemon(errOut io.Writer) func(typedRequest) (typedOutcome, error) {
	return func(r typedRequest) (typedOutcome, error) {
		r.Environ = os.Environ()
		o, err := askDaemon(r)
		if err != nil {
			fmt.Fprintf(errOut, "warning: no vxlint daemon (%v); running in this process\n", err)
			return runLocal(r)
		}
		return o, nil
	}
}

func dial(sock string) (net.Conn, error) {
	return new(net.Dialer).DialContext(context.Background(), "unix", sock)
}

// socketPath is the daemon socket of this build, under a short temp directory when the cache path would exceed the unix socket limit.
func socketPath() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(buildVersion()))
	name := hex.EncodeToString(sum[:8]) + ".sock"
	sock := filepath.Join(base, "vxc", "daemon", name)
	if len(sock) > maxSocketPath {
		sock = filepath.Join(os.TempDir(), "vxc-"+strconv.Itoa(os.Getuid()), name)
	}
	return sock, nil
}

const maxSocketPath = 100

func askDaemon(r typedRequest) (typedOutcome, error) {
	sock, err := socketPath()
	if err != nil {
		return typedOutcome{}, err
	}
	conn, err := dial(sock)
	if err != nil {
		if conn, err = startDaemon(sock); err != nil {
			return typedOutcome{}, err
		}
	}
	defer conn.Close()
	if err := json.NewEncoder(conn).Encode(r); err != nil {
		return typedOutcome{}, err
	}
	var rep reply
	if err := json.NewDecoder(conn).Decode(&rep); err != nil {
		return typedOutcome{}, err
	}
	if rep.Err != "" {
		return typedOutcome{}, errors.New(rep.Err)
	}
	return rep.Outcome, nil
}

func startDaemon(sock string) (net.Conn, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(sock), 0o700); err != nil {
		return nil, err
	}
	logf, err := os.OpenFile(strings.TrimSuffix(sock, ".sock")+".log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	defer logf.Close()
	cmd := exec.CommandContext(context.Background(), exe, "daemon", "-socket", sock)
	cmd.Stdout, cmd.Stderr = logf, logf
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	_ = cmd.Process.Release()
	var last error
	for range 100 {
		conn, err := dial(sock)
		if err == nil {
			return conn, nil
		}
		last = err
		time.Sleep(20 * time.Millisecond)
	}
	return nil, last
}

func daemonCmd(args []string, errOut io.Writer) error {
	fs := flag.NewFlagSet("vxlint daemon", flag.ContinueOnError)
	fs.SetOutput(errOut)
	idle := fs.Duration("idle", 15*time.Minute, "exit after this long without a request")
	sock := fs.String("socket", "", "socket path (default: under vxc/daemon in the user cache directory, one per vxlint build)")
	stop := fs.Bool("stop", false, "stop the daemon of this build, if one runs")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *sock == "" {
		p, err := socketPath()
		if err != nil {
			return err
		}
		*sock = p
	}
	if *stop {
		return stopDaemon(*sock)
	}
	return serve(*sock, *idle)
}

func serve(sock string, idle time.Duration) error {
	if err := os.MkdirAll(filepath.Dir(sock), 0o700); err != nil {
		return err
	}
	if c, err := dial(sock); err == nil {
		_ = c.Close()
		return fmt.Errorf("a daemon already listens on %s", sock)
	}
	_ = os.Remove(sock)
	ln, err := new(net.ListenConfig).Listen(context.Background(), "unix", sock)
	if err != nil {
		return err
	}
	defer os.Remove(sock)
	state := daemonState{mem: cache.NewMemory(), universe: typed.NewUniverse()}
	timer := time.AfterFunc(idle, func() { _ = ln.Close() })
	for {
		conn, err := ln.Accept()
		if err != nil {
			return nil
		}
		timer.Stop()
		if answer(conn, state) {
			return nil
		}
		timer.Reset(idle)
	}
}

func stopDaemon(sock string) error {
	conn, err := dial(sock)
	if err != nil {
		return nil
	}
	defer conn.Close()
	if err := json.NewEncoder(conn).Encode(typedRequest{Stop: true}); err != nil {
		return err
	}
	var rep reply
	return json.NewDecoder(conn).Decode(&rep)
}

// daemonState is what the daemon keeps between requests: the cache entries and the decoded types.
type daemonState struct {
	mem      *cache.Memory
	universe *typed.Universe
}

func answer(conn net.Conn, state daemonState) (stop bool) {
	defer conn.Close()
	var r typedRequest
	if err := json.NewDecoder(conn).Decode(&r); err != nil {
		return false
	}
	var rep reply
	if r.Stop {
		_ = json.NewEncoder(conn).Encode(rep)
		return true
	}
	o, err := runTyped(context.Background(), r, state)
	if err != nil {
		rep.Err = err.Error()
	}
	rep.Outcome = o
	_ = json.NewEncoder(conn).Encode(rep)
	return false
}
