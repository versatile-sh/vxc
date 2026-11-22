//go:build !unix

package app

import "os"

func peakKiB(*os.ProcessState) int64 { return 0 }

func selfCPU() float64 { return 0 }

func childrenCPU() float64 { return 0 }
