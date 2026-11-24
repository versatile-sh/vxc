package offcost

import (
	"fmt"

	vxdebug "github.com/versatile-sh/vxc/kit/debug"
)

var files = vxdebug.NewCounter("files")

func record(path string, n int) {
	vxdebug.RecordConfig(fmt.Sprintf("%s.yml", path), nil)
	vxdebug.RecordConfig("vxc "+path, nil)
	vxdebug.RecordConfig(path, map[string]int{"n": n})
	files.Add(int64(len(fmt.Sprint(n))))
	if n > 0 {
		vxdebug.RecordConfig(path, &struct{ N int }{n})
	}
}

func late(path string) {
	vxdebug.Event("fmt.skip", path+".go", "generated")
	if !vxdebug.Enabled() {
		return
	}
}

func joined(dir, name string) {
	vxdebug.Event("fmt.skip", dir+name, "generated")
}
