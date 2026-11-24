//go:build !unix

package debug

type usageRow struct {
	cpu float64
	rss int64
}

func usage() (self, children usageRow) { return }
