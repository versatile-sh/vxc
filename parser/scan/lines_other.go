//go:build !amd64 || purego

package scan

func appendNewlines(dst []uint32, src []byte) []uint32 { return appendNewlinesFrom(dst, src, 0) }

func indexStop(b []byte, c1, c2, c3 byte) int { return indexStopSWAR(b, c1, c2, c3) }
