//go:build unix && !darwin

package spans

import "syscall"

func maxRSSKiB(ru *syscall.Rusage) int64 { return ru.Maxrss }
