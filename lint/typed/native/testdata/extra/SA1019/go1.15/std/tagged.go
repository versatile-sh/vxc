//go:build go1.20

package std

import (
	"compress/flate"
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
)

func tagged(tr *http.Transport) {
	_, _ = ioutil.ReadFile("x")
	_ = os.SEEK_SET
	_ = tr.Dial
	_ = http.Transport{Dial: nil}
	tr.CancelRequest(nil)
	_ = filepath.HasPrefix("a", "b")
	var _ flate.ReadError
	_ = runtime.CPUProfile
	_ = syscall.SIGKILL
	_ = http.ErrWriteAfterFlush
}
