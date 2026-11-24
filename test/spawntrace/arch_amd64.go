//go:build linux && amd64

package spawntrace

import "golang.org/x/sys/unix"

const auditArch = unix.AUDIT_ARCH_X86_64

var calls = map[uint64]call{
	unix.SYS_OPEN:       {op: "open", path: 0, dirfd: noDir, flags: 1},
	unix.SYS_OPENAT:     {op: "open", path: 1, dirfd: 0, flags: 2},
	unix.SYS_OPENAT2:    {op: "open", path: 1, dirfd: 0, flags: noFlags},
	unix.SYS_STAT:       {op: "stat", path: 0, dirfd: noDir, flags: noFlags},
	unix.SYS_LSTAT:      {op: "stat", path: 0, dirfd: noDir, flags: noFlags},
	unix.SYS_NEWFSTATAT: {op: "stat", path: 1, dirfd: 0, flags: noFlags},
	unix.SYS_STATX:      {op: "stat", path: 1, dirfd: 0, flags: noFlags},
	unix.SYS_ACCESS:     {op: "stat", path: 0, dirfd: noDir, flags: noFlags},
	unix.SYS_FACCESSAT:  {op: "stat", path: 1, dirfd: 0, flags: noFlags},
	unix.SYS_FACCESSAT2: {op: "stat", path: 1, dirfd: 0, flags: noFlags},
	unix.SYS_READLINK:   {op: "open", path: 0, dirfd: noDir, flags: noFlags},
	unix.SYS_READLINKAT: {op: "open", path: 1, dirfd: 0, flags: noFlags},
	unix.SYS_EXECVE:     {op: "open", path: 0, dirfd: noDir, flags: noFlags},
	unix.SYS_EXECVEAT:   {op: "open", path: 1, dirfd: 0, flags: noFlags},
}

func decode(r *regs) (uint64, [5]uint64) {
	return r[15], [5]uint64{r[14], r[13], r[12], r[7], r[9]}
}
