package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/versatile-sh/vxc/test/build"
	"github.com/versatile-sh/vxc/test/linktool"
)

const (
	shareLinkSetting = "VXTEST_SHARE_LINK"
	sharingWord      = "sharing"
)

func (o options) sharedLinks(ctx context.Context, stderr io.Writer) *build.SharedLinks {
	setting := o.env.get(shareLinkSetting)
	if setting == "" || setting == "off" || o.build != "scheduled" || o.dry || o.remote != "" {
		return nil
	}
	s := &build.SharedLinks{Check: o.env.get(shareLinkSetting+"_CHECK") != ""}
	if to := o.env.get(shareLinkSetting + "_LOG"); filepath.IsAbs(to) {
		s.Log = func(pkg, what string) { noteSharedLink(to, "link "+pkg+": "+what) }
	} else if to != "" {
		s.Log = func(pkg, what string) { fmt.Fprintf(stderr, "vxtest: link %s: %s\n", pkg, what) }
	}
	if setting != "auto" {
		s.Linker = func(linktool.Toolchain) string { return setting }
		return s
	}
	cache, err := o.env.userCacheDir()
	if err != nil || !served.Load() {
		return nil
	}
	dir := linkersDir(cache)
	s.Linker = func(t linktool.Toolchain) string {
		path, ready, _ := sharingLinker(dir, t)
		if !ready {
			return ""
		}
		return path
	}
	s.Build = func(t linktool.Toolchain) {
		if path, _, wanted := sharingLinker(dir, t); wanted {
			_ = startDetached(ctx, o.env.list(), linkToolWord, path, t.GOROOT, t.Version, t.Tools, sharingWord)
		}
	}
	return s
}

func noteSharedLink(name, line string) {
	root, err := os.OpenRoot(filepath.Dir(name))
	if err != nil {
		return
	}
	defer root.Close()
	f, err := root.OpenFile(filepath.Base(name), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(line + "\n")
}

func sharingLinker(dir string, t linktool.Toolchain) (path string, ready, wanted bool) {
	t.Sharing = true
	path, err := linktool.Path(dir, t)
	if err != nil {
		return "", false, false
	}
	ready, wanted = linktool.Ready(path)
	return path, ready, wanted
}
