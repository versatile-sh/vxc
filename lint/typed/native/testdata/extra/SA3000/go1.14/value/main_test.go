package value

import "testing"

type Runner struct{}

func (Runner) Run() int { return 0 }

func TestMain(m *testing.M) {
	var r Runner
	r.Run()
	m.Run()
}
