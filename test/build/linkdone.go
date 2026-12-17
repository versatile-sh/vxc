package build

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/versatile-sh/vxc/test/recovery"
)

const doneFD = "VXDONE=3"

func (c compiler) startLinker(ctx context.Context, dir, pkg, path string, args, env []string, locks []*os.File) error {
	r, w, err := os.Pipe()
	if err != nil {
		return err
	}
	defer r.Close()
	var out bytes.Buffer
	cmd := exec.CommandContext(context.WithoutCancel(ctx), path, args...)
	cmd.Dir, cmd.Env, cmd.Stdout, cmd.Stderr, cmd.ExtraFiles = dir, append(env[:len(env):len(env)], doneFD), &out, &out, append([]*os.File{w}, locks...)
	err = Below(cmd, cmd.Start)
	_ = w.Close()
	if err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() { _ = cmd.Process.Kill() })
	n, _ := r.Read(make([]byte, 1))
	if stop() && n == 1 {
		go func() {
			defer recovery.Catch(ctx)
			_ = cmd.Wait()
		}()
		return nil
	}
	err = cmd.Wait()
	if cerr := ctx.Err(); cerr != nil {
		return cerr
	}
	if err != nil {
		return &CompileError{Package: pkg, Tool: filepath.Base(path), Work: c.work, Output: out.String()}
	}
	return nil
}
