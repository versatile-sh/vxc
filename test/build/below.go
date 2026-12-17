package build

import "os/exec"

const belowTests = 10

// Below starts cmd through start with a lower priority than the run has, so that what builds leaves the processors to the tests. The
// processes of cmd inherit it. On Windows, and where the system refuses, cmd keeps the priority of the run.
func Below(cmd *exec.Cmd, start func() error) error { return startBelow(cmd, start) }
