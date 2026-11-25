package offcost

import (
	vxdebug "github.com/versatile-sh/vxc/kit/debug"
)

var files = vxdebug.NewCounter("files")

func record(path string, n int, cfg *struct{ N int }) {
	vxdebug.RecordConfig(path, cfg)
	files.Add(int64(len(path)))
	files.Max(int64(n))
	if vxdebug.Enabled() {
		vxdebug.RecordConfig("vxc "+path, map[string]int{"n": n})
	}
	defer files.Add(1)
}

func early(path string) {
	if !vxdebug.Enabled() {
		return
	}
	vxdebug.Event("fmt.skip", path+".go", "generated")
}

func counted(n int) {
	files.Add(int64(n + 1))
}
