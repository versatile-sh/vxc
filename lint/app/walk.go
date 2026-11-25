package app

import (
	"strings"

	"github.com/versatile-sh/vxc/lint/golang"
)

type walking struct {
	paths  <-chan string
	done   chan struct{}
	fail   chan error
	ext    string
	protos []string
}

func startWalk(root, ext string) *walking {
	paths := make(chan string, 4096)
	w := &walking{paths: paths, done: make(chan struct{}), fail: make(chan error, 1), ext: ext}
	go func() {
		defer close(paths)
		w.fail <- golang.WalkFilesExt(root, ext, func(p string) bool {
			select {
			case paths <- p:
				return true
			case <-w.done:
				return false
			}
		})
	}()
	return w
}

func (w *walking) err() error { return <-w.fail }

func (w *walking) stop() { close(w.done) }

func (w *walking) feed(excluded, kept func(string) bool, found *int) func(emit func(string)) {
	return func(emit func(string)) {
		for p := range w.paths {
			if w.ext != "" && strings.HasSuffix(p, w.ext) {
				if !excluded(p) && kept(p) {
					w.protos = append(w.protos, p)
				}
				continue
			}
			*found++
			if !excluded(p) && kept(p) {
				emit(p)
			}
		}
	}
}
