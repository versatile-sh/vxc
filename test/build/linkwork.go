package build

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/test/recovery"
)

const (
	queueDir       = "todo"
	oldQueueDir    = "queue"
	saidFile       = "said"
	saidBytes      = 64 << 10
	runLock        = "run.lock"
	workLock       = "work.lock"
	linkerLock     = "linker.lock"
	queueLimit     = 32
	savesPerRun    = 64
	laterPerRun    = 16
	aheadPerRun    = 16
	aheadHeld      = 64
	editsFile      = "edits"
	keptKinds      = 2000
	unprovedUnused = 24 * time.Hour
	workTick       = 50 * time.Millisecond
	memoryTries    = 40
	linkTries      = 5
	linkReserve    = 512 << 20
)

type queued struct {
	Save    *SaveJob
	Compare *LinkJob
}

// BackgroundLinks does the work that runs left in a folder of saved links.
type BackgroundLinks struct {
	Dir string
	// Env is the environment of the worker. Links get it without Go's variables, and with those that the run has left.
	Env []string
	Now func() time.Time
	// Free tells how much memory new processes may take.
	Free func() (bytes int64, known bool)
	// Share, when set, bounds the bytes of the folder instead of savedBytes.
	Share int64
}

func enqueue(links string, q queued, now time.Time) error {
	b, err := json.Marshal(q)
	if err != nil {
		return err
	}
	dir := filepath.Join(links, queueDir)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".new-")
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	err = errors.Join(err, f.Close())
	if err == nil {
		err = os.Rename(f.Name(), filepath.Join(dir, fmt.Sprintf("%020d-%s", now.UnixNano(), strings.TrimPrefix(filepath.Base(f.Name()), ".new-"))))
	}
	if err != nil {
		_ = os.Remove(f.Name())
	}
	return err
}

func waiting(links string) []string {
	entries, _ := os.ReadDir(filepath.Join(links, queueDir))
	var out []string
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), ".") {
			out = append(out, filepath.Join(links, queueDir, e.Name()))
		}
	}
	return out
}

// Run works until nothing is left or ctx ends, and returns at once when another process is at it already.
// A comparison that cannot be made stays due; what went wrong is the error, left for the next run to print.
func (w BackgroundLinks) Run(ctx context.Context) error {
	var all []error
	defer func() {
		if err := errors.Join(all...); err != nil {
			msg := err.Error() + "\n"
			_ = writeFile(filepath.Join(w.Dir, saidFile), []byte(msg[:min(len(msg), saidBytes)]))
		}
	}()
	done := map[string]bool{}
	share := linkShare{w.Dir, cmp.Or(w.Share, savedBytes)}
	if len(waiting(w.Dir)) == 0 {
		if unlock, ok := tryLock(filepath.Join(w.Dir, workLock), true); ok {
			share.trim(w.Now(), w.busy() || len(waiting(w.Dir)) > 0)
			unlock()
		}
	}
	for ctx.Err() == nil && len(undone(w.Dir, done)) > 0 {
		unlock, ok := tryLock(filepath.Join(w.Dir, workLock), true)
		if !ok {
			break
		}
		all = append(all, w.work(ctx, done))
		share.trim(w.Now(), w.busy() || len(waiting(w.Dir)) > 0)
		unlock()
	}
	return errors.Join(all...)
}

func undone(links string, done map[string]bool) []string {
	return slices.DeleteFunc(waiting(links), func(name string) bool { return done[name] })
}

func (w BackgroundLinks) work(ctx context.Context, done map[string]bool) error {
	var all []error
	compares, again, sum := map[string]*LinkJob{}, map[string]*SaveJob{}, rememberedSums()
	finish := func(name string) {
		done[name] = true
		_ = os.Remove(name)
	}
	for ctx.Err() == nil {
		todo, save := undone(w.Dir, done), false
		for _, name := range todo {
			if compares[name] != nil || again[name] != nil {
				continue
			}
			var q queued
			raw, err := readFile(name)
			if err == nil {
				err = json.Unmarshal(raw, &q)
			}
			switch {
			case err != nil || q.Save == nil && q.Compare == nil:
				finish(name)
			case q.Save != nil && q.Save.Again != nil:
				again[name] = q.Save
			case q.Save != nil:
				save = true
				finish(name)
				if err := w.complete(ctx, *q.Save, sum); err != nil {
					all = append(all, fmt.Errorf("%s: link not saved: %w", q.Save.Package, err))
				}
			default:
				compares[name] = q.Compare
			}
		}
		if save {
			continue
		}
		if len(compares) == 0 {
			if len(again) == 0 {
				return errors.Join(all...)
			}
			name := nextAgain(again)
			if err := w.saveAgain(ctx, *again[name], sum); err != nil {
				all = append(all, err)
			}
			delete(again, name)
			finish(name)
			continue
		}
		name := slices.Min(slices.Collect(maps.Keys(compares)))
		j := compares[name]
		delete(compares, name)
		if err := w.compare(ctx, j); err != nil {
			all = append(all, err)
		}
		_ = os.RemoveAll(j.Dir)
		finish(name)
	}
	return errors.Join(all...)
}

func workerRuns(links string) bool {
	unlock, ok := tryLock(filepath.Join(links, workLock), true)
	if ok {
		unlock()
	}
	return !ok
}

func linkEnv(env []string) []string {
	var out []string
	for _, e := range env {
		switch name, _, _ := strings.Cut(e, "="); name {
		case "GOROOT", "GOOS", "GOARCH", "GOAMD64", "GOEXPERIMENT", "GOFIPS140", "GO_EXTLINK_ENABLED":
			out = append(out, e)
		}
	}
	return out
}

func searchPaths(env []string) string {
	last := map[string]string{}
	for _, e := range env {
		name, v, _ := strings.Cut(e, "=")
		last[name] = v
	}
	h := sha256.New()
	for _, name := range []string{"PATH", "LIBRARY_PATH", "COMPILER_PATH", "GCC_EXEC_PREFIX"} {
		v, ok := last[name]
		fmt.Fprintf(h, "%s %v %d %s\n", name, ok, len(v), v)
	}
	return hex.EncodeToString(h.Sum(nil)[:12])
}

func (w BackgroundLinks) env(left []string, paths string) ([]string, error) {
	if searchPaths(w.Env) != paths {
		return nil, errors.New("the search paths are not those of the run")
	}
	var out []string
	for _, e := range w.Env {
		if !strings.HasPrefix(e, "GO") && !strings.HasPrefix(e, "VX") {
			out = append(out, e)
		}
	}
	return append(out, left...), nil
}

func dropOldQueues(links string) {
	mark := filepath.Join(links, "no-environment")
	if exists(mark) {
		return
	}
	_ = os.RemoveAll(filepath.Join(links, oldQueueDir))
	jobs, _ := filepath.Glob(filepath.Join(links, "*", ".job-*", "job.json"))
	lists, _ := filepath.Glob(filepath.Join(links, "saves-*"))
	for _, j := range slices.Concat(jobs, lists) {
		_ = os.Remove(j)
	}
	_ = writeFile(mark, nil)
}

func nextAgain(again map[string]*SaveJob) string {
	best := ""
	for _, name := range slices.Sorted(maps.Keys(again)) {
		if best == "" {
			best = name
			continue
		}
		if before(name, best, again) {
			best = name
		}
	}
	return best
}

func before(a, b string, again map[string]*SaveJob) bool {
	x, y := again[a].Again, again[b].Again
	switch {
	case x.Ahead != y.Ahead:
		return y.Ahead
	case runOf(a) != runOf(b):
		return runOf(a) > runOf(b)
	case x.Ahead:
		return x.Order < y.Order
	}
	return x.Took > y.Took
}

func runOf(name string) string {
	run, _, _ := strings.Cut(filepath.Base(name), "-")
	return run
}

func (w BackgroundLinks) saveAgain(ctx context.Context, j SaveJob, sum func(string) (string, error)) error {
	lost := func(why string) error {
		_ = os.RemoveAll(j.Dir)
		return fmt.Errorf("%s: link not saved: %s", j.Package, why)
	}
	if cur, err := os.Stat(filepath.Join(j.Slot, "current")); err == nil && supersedes(cur, j.Dir) {
		_ = os.RemoveAll(j.Dir)
		return nil
	}
	if !roomFor(w.Dir, diskReserve) {
		return lost("the disk is almost full")
	}
	a := j.Again
	env, err := w.env(a.Env, a.Paths)
	if err != nil {
		return lost(err.Error())
	}
	link := fullAgain{dir: j.Dir, linker: a.Linker, args: a.Args, env: append(env, "VXSTATE="+filepath.Join(j.Dir, "state")), files: j.Files, modinfo: j.Modinfo}
	if why := w.whenFree(ctx, a.Size, func() error { return w.run(ctx, link, filepath.Join(j.Dir, "base.test")) }); why != nil {
		return lost(why.Error())
	}
	if err := j.finish(sum); err != nil {
		return fmt.Errorf("%s: link not saved: %w", j.Package, err)
	}
	return nil
}

func rememberedSums() func(path string) (string, error) {
	var mu sync.Mutex
	known := map[string]func() (string, error){}
	return func(path string) (string, error) {
		id, err := fileIdentity(path)
		if err != nil {
			return "", err
		}
		if i := strings.LastIndex(id, ":"); i > 0 {
			id = id[:i]
		}
		mu.Lock()
		sum := known[id]
		if sum == nil {
			sum = sync.OnceValues(func() (string, error) { return fileSum(path) })
			known[id] = sum
		}
		mu.Unlock()
		return sum()
	}
}

func (w BackgroundLinks) complete(ctx context.Context, j SaveJob, sum func(string) (string, error)) error {
	for {
		unlock, ok := tryLock(filepath.Join(j.Dir, linkerLock), true)
		if ok {
			unlock()
			return j.finish(sum)
		}
		if !pause(ctx) {
			_ = os.RemoveAll(j.Dir)
			return ctx.Err()
		}
	}
}

func pause(ctx context.Context) bool {
	t := time.NewTimer(workTick)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func (w BackgroundLinks) busy() bool {
	unlock, ok := tryLock(filepath.Join(w.Dir, runLock), true)
	if ok {
		unlock()
	}
	return !ok
}

func linkNeed(binary int64) int64 { return 128<<20 + 16*binary }

func (w BackgroundLinks) compare(ctx context.Context, j *LinkJob) error {
	fi, err := os.Stat(filepath.Join(j.Dir, "made.test"))
	if err == nil {
		err = w.whenFree(ctx, fi.Size(), func() error { return w.relinkAndCompare(ctx, j) })
	}
	if err == nil || errors.Is(err, errDiffers) {
		return err
	}
	return fmt.Errorf("%s: the patched test binary was not compared: %w", j.Package, err)
}

func (w BackgroundLinks) whenFree(ctx context.Context, binary int64, link func() error) error {
	short, stopped := 0, 0
	for {
		if w.busy() {
			switch {
			case !exists(w.Dir):
				return errors.New("the saved links were removed")
			case !pause(ctx):
				return errors.New("no time without a run")
			}
			continue
		}
		if free, known := w.Free(); known && free < linkNeed(binary)+linkReserve {
			if short++; short > memoryTries || !pause(ctx) {
				return errors.New("too little memory")
			}
			continue
		}
		err := link()
		switch {
		case err == nil || errors.Is(err, errDiffers):
			return err
		case ctx.Err() != nil:
			return errors.New("no time left")
		case !errors.Is(err, errStopped):
			return err
		}
		if stopped++; stopped >= linkTries {
			return errors.New("a run came in between every time")
		}
	}
}

var (
	errStopped = errors.New("stopped for a run")
	errDiffers = errors.New("differs from a full link: patched linking is off for this version, and all results that rest on it were dropped")
)

type fullAgain struct {
	dir, linker string
	args, env   []string
	files       map[string]string
	modinfo     []byte
}

func (w BackgroundLinks) run(ctx context.Context, l fullAgain, out string) error {
	cfg := importcfg(maps.Clone(l.files))
	mainA := cfg["main"]
	delete(cfg, "main")
	cf := filepath.Join(l.dir, "importcfg")
	if err := cfg.write(cf, fmt.Sprintf("modinfo %q\n", l.modinfo)); err != nil {
		return err
	}
	tmp := filepath.Join(l.dir, "tmp")
	if err := os.MkdirAll(tmp, 0o700); err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	cmd := exec.CommandContext(ctx, l.linker, slices.Concat([]string{"-o", out, "-importcfg", cf}, l.args, []string{mainA})...)
	var msg bytes.Buffer
	cmd.Dir, cmd.Env, cmd.Stdout, cmd.Stderr = l.dir, append(l.env[:len(l.env):len(l.env)], "TMPDIR="+tmp), &msg, &msg
	if err := cmd.Start(); err != nil {
		return err
	}
	ended := make(chan error, 1)
	go func() {
		defer recovery.Catch(ctx)
		ended <- cmd.Wait()
	}()
	tick := time.NewTicker(workTick)
	defer tick.Stop()
	for {
		select {
		case err := <-ended:
			if err != nil {
				return fmt.Errorf("%s: %w: %s", l.linker, err, msg.Bytes())
			}
			return nil
		case <-tick.C:
			if w.busy() {
				_ = cmd.Process.Kill()
				killed := <-ended
				_ = killed
				return errStopped
			}
		}
	}
}

func (w BackgroundLinks) relinkAndCompare(ctx context.Context, j *LinkJob) error {
	out, made := filepath.Join(j.Dir, "stock.test"), filepath.Join(j.Dir, "made.test")
	env, err := w.env(j.Env, j.Paths)
	if err != nil {
		return err
	}
	if err := w.run(ctx, fullAgain{j.Dir, j.Linker, j.Args, env, j.Files, j.Modinfo}, out); err != nil {
		return err
	}
	a, err := fileSum(made)
	if err != nil {
		return err
	}
	b, err := fileSum(out)
	if err != nil {
		return err
	}
	if a != b {
		err := fmt.Errorf("the patched test binary of %s %w", j.Package, errDiffers)
		turnOff(j.Links, j.Version, err.Error())
		_ = os.Remove(filepath.Join(j.Slot, "current"))
		_ = os.Rename(made, filepath.Join(j.Slot, "wrong.test"))
		return err
	}
	return j.confirm(made)
}

type linkFile struct {
	size, links int64
	here        int64
}

type kept struct {
	dir  string
	used time.Time
	own  int64
	ids  []string
}

func (k *kept) add(name string, files map[string]*linkFile) {
	_ = filepath.WalkDir(name, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if fi, ierr := d.Info(); ierr == nil {
				k.count(fi, files)
			}
		}
		return nil
	})
}

func (k *kept) count(fi fs.FileInfo, files map[string]*linkFile) {
	n := linkCount(fi)
	if n < 2 {
		k.own += fi.Size()
		return
	}
	id := inode(fi)
	if files[id] == nil {
		files[id] = &linkFile{size: fi.Size(), links: n}
	}
	files[id].here++
	k.ids = append(k.ids, id)
}

func supersedes(cur os.FileInfo, dir string) bool {
	mine, err := os.Stat(dir)
	return err != nil || cur.ModTime().After(mine.ModTime())
}

func (s linkShare) trim(now time.Time, pending bool) {
	before := s.read()
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return
	}
	files := map[string]*linkFile{}
	var all []*kept
	for _, e := range entries {
		dir := filepath.Join(s.dir, e.Name())
		switch {
		case !e.IsDir() || e.Name() == queueDir || e.Name() == "linkers":
		case e.Name() == unprovedDir:
			all = append(all, unprovedParts(dir, now, files)...)
		case e.Name() == "kinds":
			if known, err := os.ReadDir(dir); err == nil && len(known) > keptKinds {
				_ = os.RemoveAll(dir)
			}
		default:
			all = append(all, slotPart(dir, now, files))
		}
	}
	slices.SortFunc(all, func(a, b *kept) int { return b.used.Compare(a.used) })
	var total, unused int64
	held := map[string]int64{}
	for _, k := range all {
		add, idle := k.own, now.Sub(k.used) > savedIdle
		for _, id := range k.ids {
			if f := files[id]; held[id] == 0 && f.here == f.links {
				add += f.size
			}
			held[id]++
		}
		if total+add > s.limit || idle && total+add > s.limit/4*3 || now.Sub(k.used) > savedUnused {
			_ = os.RemoveAll(k.dir)
			for _, id := range k.ids {
				held[id]--
			}
			continue
		}
		total += add
		if idle {
			unused += add
		}
	}
	lines := before.lines
	if pending {
		lines = 0
	}
	s.counted(total, unused, lines)
}

func slotPart(dir string, now time.Time, files map[string]*linkFile) *kept {
	k := &kept{dir: dir}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return k
	}
	current, _ := readFile(filepath.Join(dir, "current"))
	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			continue
		}
		name := filepath.Join(dir, e.Name())
		unfinished := strings.HasPrefix(e.Name(), ".") || strings.HasPrefix(e.Name(), savedPrefix) && e.Name() != string(current)
		if unfinished && now.Sub(info.ModTime()) > leftoverAge {
			_ = os.RemoveAll(name)
			continue
		}
		if info.ModTime().After(k.used) {
			k.used = info.ModTime()
		}
		k.add(name, files)
	}
	return k
}

func unprovedParts(root string, now time.Time, files map[string]*linkFile) []*kept {
	var out []*kept
	results, _ := filepath.Glob(filepath.Join(root, "*", "results"))
	for _, dir := range results {
		k := &kept{dir: dir}
		if fi, err := os.Stat(filepath.Join(filepath.Dir(dir), "used")); err == nil {
			k.used = fi.ModTime()
		}
		k.add(dir, files)
		out = append(out, k)
	}
	pkgs, _ := filepath.Glob(filepath.Join(root, "*", "bin", "*"))
	for _, dir := range pkgs {
		k := &kept{dir: dir}
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		newest := ""
		for _, e := range entries {
			if fi, err := e.Info(); err == nil && fi.Size() > 0 && fi.ModTime().After(k.used) {
				newest, k.used = e.Name(), fi.ModTime()
			}
		}
		for _, e := range entries {
			if !strings.HasPrefix(e.Name(), newest) || now.Sub(k.used) > unprovedUnused {
				_ = os.Remove(filepath.Join(dir, e.Name()))
			}
		}
		k.add(dir, files)
		out = append(out, k)
	}
	return out
}
