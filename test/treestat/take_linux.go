package treestat

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/kit/safe"
	"golang.org/x/sys/unix"
)

const (
	walkers = 8
	objects = "objects"
	gitDir  = ".git"
)

var steady = []int64{unix.EXT4_SUPER_MAGIC, unix.BTRFS_SUPER_MAGIC, unix.XFS_SUPER_MAGIC, unix.OVERLAYFS_SUPER_MAGIC, unix.TMPFS_MAGIC, unix.F2FS_SUPER_MAGIC, 0x2fc12fc1}

type walk struct {
	root  string
	skip  []string
	limit int
	dev   uint64
	mu    sync.Mutex
	wg    sync.WaitGroup
	slots chan struct{}
	dirs  map[string][]byte
	files int
	last  int64
	err   error
	bad   safe.Guard
}

// Take reports the state of the files below root, the directories skip and git's object store apart. A directory is known
// by its path and permissions: its time also moves when a scratch file comes and goes.
func Take(root string, limit int, skip ...string) (Tree, error) {
	var sfs unix.Statfs_t
	var st unix.Stat_t
	if err := errors.Join(unix.Statfs(root, &sfs), unix.Lstat(root, &st)); err != nil {
		return Tree{}, err
	}
	if !slices.Contains(steady, sfs.Type) {
		return Tree{}, fmt.Errorf("%w: %s is on a file system whose change times are not trusted", ErrUnknown, root)
	}
	w := &walk{root: root, skip: skip, limit: limit, dev: st.Dev, slots: make(chan struct{}, walkers), dirs: map[string][]byte{}}
	w.dir(root)
	w.wg.Wait()
	w.bad.Rethrow()
	if w.err != nil {
		return Tree{}, w.err
	}
	h := sha256.New()
	names := make([]string, 0, len(w.dirs))
	for name := range w.dirs {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		h.Write(w.dirs[name])
	}
	return Tree{Digest: hex.EncodeToString(h.Sum(nil)), Newest: w.last, Files: w.files}, nil
}

func (w *walk) fail(err error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.err == nil {
		w.err = err
	}
}

func (w *walk) dir(dir string) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	if err != nil {
		w.fail(fmt.Errorf("%w: %w", ErrUnknown, err))
		return
	}
	text := append([]byte(dir), 0)
	var newest int64
	var below []string
	for _, e := range entries {
		path := filepath.Join(dir, e.Name())
		if slices.Contains(w.skip, path) || e.Name() == objects && filepath.Base(dir) == gitDir {
			continue
		}
		var st unix.Stat_t
		if err := unix.Lstat(path, &st); errors.Is(err, unix.ENOENT) {
			continue
		} else if err != nil {
			w.fail(fmt.Errorf("%w: %s: %w", ErrUnknown, path, err))
			return
		}
		if st.Dev != w.dev {
			w.fail(fmt.Errorf("%w: %s is another file system", ErrUnknown, path))
			return
		}
		text = append(append(text, e.Name()...), 0)
		text = append(strconv.AppendUint(text, uint64(st.Mode), 8), ' ')
		switch st.Mode & unix.S_IFMT {
		case unix.S_IFDIR:
			below = append(below, path)
			continue
		case unix.S_IFLNK:
			to, err := w.link(path)
			if err != nil {
				w.fail(err)
				return
			}
			text = append(append(text, to...), 0)
		}
		for _, v := range []int64{st.Size, st.Mtim.Nano(), st.Ctim.Nano(), int64(st.Ino)} {
			text = append(strconv.AppendInt(text, v, 36), ' ')
		}
		newest = max(newest, st.Mtim.Nano(), st.Ctim.Nano())
	}
	sum := sha256.Sum256(text)
	w.mu.Lock()
	w.dirs[dir] = sum[:]
	w.files += len(entries)
	w.last = max(w.last, newest)
	if w.files > w.limit && w.err == nil {
		w.err = fmt.Errorf("%w: more than %d files", ErrUnknown, w.limit)
	}
	stop := w.err != nil
	w.mu.Unlock()
	if stop {
		return
	}
	for _, d := range below {
		select {
		case w.slots <- struct{}{}:
			w.wg.Go(func() {
				defer w.bad.Done(func() { <-w.slots })
				w.dir(d)
			})
		default:
			w.dir(d)
		}
	}
}

func (w *walk) link(path string) (string, error) {
	to, err := os.Readlink(path)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrUnknown, err)
	}
	real, err := filepath.EvalSymlinks(path)
	if errors.Is(err, fs.ErrNotExist) && !filepath.IsAbs(to) && inside(filepath.Join(filepath.Dir(path), to), w.root) {
		return to, nil
	}
	if err != nil || !inside(real, w.root) || slices.ContainsFunc(w.skip, func(s string) bool { return inside(real, s) }) || strings.Contains(real+"/", "/"+gitDir+"/"+objects+"/") {
		return "", fmt.Errorf("%w: the link %s leaves it", ErrUnknown, path)
	}
	return to, nil
}

func inside(path, dir string) bool {
	return path == dir || strings.HasPrefix(path, dir+"/")
}
