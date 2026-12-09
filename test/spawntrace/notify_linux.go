//go:build linux && (amd64 || arm64)

package spawntrace

import (
	"encoding/binary"
	"errors"
	"os"
	"strconv"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/unix"
)

const (
	notifSize     = 80
	notifRespSize = 24
	dataSize      = 64
)

type notifData struct {
	nr   int32
	arch uint32
	ip   uint64
	args [6]uint64
}

type notif struct {
	id    uint64
	pid   uint32
	flags uint32
	data  notifData
}

type notifResp struct {
	id    uint64
	val   int64
	error int32
	flags uint32
}

type notifier struct {
	*tracer
	fd     int
	pidfds map[uint32]int
}

var notifySupported = sync.OnceValue(func() bool {
	var u unix.Utsname
	if unix.Uname(&u) != nil || !atLeast(unix.ByteSliceToString(u.Release[:]), 5, 10) {
		return false
	}
	var sizes [3]uint16
	if _, _, e := unix.Syscall(unix.SYS_SECCOMP, unix.SECCOMP_GET_NOTIF_SIZES, 0, uintptr(unsafe.Pointer(&sizes))); e != 0 {
		return false
	}
	return sizes == [3]uint16{notifSize, notifRespSize, dataSize}
})

func notifying() bool {
	return !ptraceOnly.Load() && notifySupported()
}

func atLeast(release string, major, minor int) bool {
	parts := strings.SplitN(release, ".", 3)
	if len(parts) < 2 {
		return false
	}
	ma, err1 := strconv.Atoi(parts[0])
	mi, err2 := strconv.Atoi(strings.TrimRightFunc(parts[1], func(r rune) bool { return r < '0' || r > '9' }))
	if err1 != nil || err2 != nil {
		return false
	}
	return ma > major || ma == major && mi >= minor
}

func notified(pid int, goW, ackR *os.File, roots []string, rootGone chan<- struct{}, done chan<- result) bool {
	_, werr := goW.Write([]byte{modeNotify})
	goW.Close()
	var fdb [4]byte
	if werr != nil || !readFull(ackR, fdb[:]) {
		return false
	}
	pidfd, err := unix.PidfdOpen(pid, 0)
	if err != nil {
		return false
	}
	listener, err := unix.PidfdGetfd(pidfd, int(int32(binary.LittleEndian.Uint32(fdb[:]))), 0)
	if err != nil {
		unix.Close(pidfd)
		return false
	}
	_, _, _ = unix.Syscall(unix.SYS_IOCTL, uintptr(listener), unix.SECCOMP_IOCTL_NOTIF_SET_FLAGS, unix.SECCOMP_USER_NOTIF_FD_SYNC_WAKE_UP)
	n := &notifier{
		tracer: &tracer{roots: roots, reads: map[Read]struct{}{}, complete: true, page: uintptr(os.Getpagesize())},
		fd:     listener,
		pidfds: map[uint32]int{},
	}
	go func() {
		n.serve(pidfd, rootGone)
		if !n.complete {
			_ = unix.PidfdSendSignal(pidfd, unix.SIGKILL, nil, 0)
		}
		unix.Close(pidfd)
		n.close()
		done <- n.result()
	}()
	return true
}

func (n *notifier) serve(pidfd int, rootGone chan<- struct{}) {
	fds := []unix.PollFd{{Fd: int32(n.fd), Events: unix.POLLIN}, {Fd: int32(pidfd), Events: unix.POLLIN}, {Fd: -1, Events: unix.POLLIN}}
	defer func() {
		if fds[1].Fd >= 0 {
			close(rootGone)
		}
		if fds[2].Fd >= 0 {
			unix.Close(int(fds[2].Fd))
		}
	}()
	for {
		if _, err := unix.Poll(fds, -1); err != nil {
			if errors.Is(err, unix.EINTR) {
				continue
			}
			n.complete = false
			return
		}
		if fds[1].Fd >= 0 && fds[1].Revents != 0 {
			fds[1].Fd = -1
			close(rootGone)
			tfd, err := expiry()
			if err != nil {
				n.complete = false
				return
			}
			fds[2].Fd = int32(tfd)
		}
		if fds[2].Fd >= 0 && fds[2].Revents != 0 {
			n.complete = false
			return
		}
		switch ev := fds[0].Revents; {
		case ev&unix.POLLIN != 0:
			if !n.next() {
				n.complete = false
				return
			}
		case ev&(unix.POLLHUP|unix.POLLERR|unix.POLLNVAL) != 0:
			return
		}
	}
}

func expiry() (int, error) {
	fd, err := unix.TimerfdCreate(unix.CLOCK_MONOTONIC, unix.TFD_CLOEXEC)
	if err != nil {
		return -1, err
	}
	spec := unix.ItimerSpec{Value: unix.NsecToTimespec(int64(grace))}
	if err := unix.TimerfdSettime(fd, 0, &spec, nil); err != nil {
		unix.Close(fd)
		return -1, err
	}
	return fd, nil
}

func (n *notifier) next() bool {
	var req notif
	if e := n.ioctl(unix.SECCOMP_IOCTL_NOTIF_RECV, unsafe.Pointer(&req)); e != 0 {
		return e == unix.EINTR || e == unix.ENOENT
	}
	n.track(req.pid, req.id)
	if req.data.arch != auditArch {
		n.complete = n.complete && !n.valid(req.id)
	} else {
		a := req.data.args
		read, found, lost := n.observe(int(req.pid), uint64(uint32(req.data.nr)), [5]uint64{a[0], a[1], a[2], a[3], a[4]})
		if (found || lost) && n.valid(req.id) {
			n.complete = n.complete && !lost
			if found {
				n.reads[read] = struct{}{}
			}
		}
	}
	resp := notifResp{id: req.id, flags: unix.SECCOMP_USER_NOTIF_FLAG_CONTINUE}
	e := n.ioctl(unix.SECCOMP_IOCTL_NOTIF_SEND, unsafe.Pointer(&resp))
	return e == 0 || e == unix.ENOENT
}

func (n *notifier) ioctl(req uintptr, arg unsafe.Pointer) unix.Errno {
	_, _, e := unix.Syscall(unix.SYS_IOCTL, uintptr(n.fd), req, uintptr(arg))
	return e
}

func (n *notifier) valid(id uint64) bool {
	return n.ioctl(unix.SECCOMP_IOCTL_NOTIF_ID_VALID, unsafe.Pointer(&id)) == 0
}

func (n *notifier) track(pid uint32, id uint64) {
	if _, ok := n.pidfds[pid]; ok {
		return
	}
	fd, err := unix.PidfdOpen(int(pid), 0)
	if err != nil {
		n.pidfds[pid] = -1
		return
	}
	if !n.valid(id) {
		unix.Close(fd)
		fd = -1
	}
	n.pidfds[pid] = fd
}

func (n *notifier) close() {
	for _, fd := range n.pidfds {
		if fd < 0 {
			continue
		}
		if !n.complete {
			_ = unix.PidfdSendSignal(fd, unix.SIGKILL, nil, 0)
		}
		unix.Close(fd)
	}
	unix.Close(n.fd)
}
