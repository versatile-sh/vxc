//go:build !unix

package spans

import "os"

func readUsage() usage { return usage{} }

func childRSSKiB(*os.ProcessState) int64 { return 0 }
