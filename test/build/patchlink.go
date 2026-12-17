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
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/kit/debug"
	"github.com/versatile-sh/vxc/test/linktool"
	"github.com/versatile-sh/vxc/test/relink"
)

// PatchConfig says where links are saved and how often a patched binary is compared with a full link.
type PatchConfig struct {
	// Linker is the linker that saves its state and writes the bytes of the stock one.
	Linker string
	// Linkers, when Linker is empty, finds the one for the toolchain of a link and remembers which are missing.
	Linkers *linktool.Source
	// Check is the comparison with a full link in the background: CheckAll, CheckSome or CheckNone.
	Check string
	Now   func() time.Time
	// Ahead saves links of packages that nobody has edited yet, after the run, so that their first edit finds one. Edited says the
	// same for a folder in which an edit was seen before.
	Ahead, Edited bool
	// Recent, when set, is the time of the last change to the sources that a package is made of.
	Recent func(pkg string) time.Time
	// Free, when set, tells how much memory new processes may take; below the need of a link that writes its state, none is saved.
	Free func() (bytes int64, known bool)
	// Built, when set, tells whether a test binary of the package is kept: then its first link here comes from an edit.
	Built func(pkg string) bool
	// Share, when set, bounds the bytes of the folder instead of savedBytes.
	Share int64
	// Log, when set, is told for every link whether it was patched or why not.
	Log func(pkg, what string)
}

// The values of PatchConfig.Check.
const (
	CheckAll  = "all"
	CheckSome = "some"
	CheckNone = "none"
)

const (
	savedFormat   = "vxtest saved link 2"
	checkEvery    = 20
	savedBytes    = 1 << 30
	savedUnused   = 5 * 24 * time.Hour
	savedIdle     = time.Hour
	leftoverAge   = time.Hour
	diskReserve   = 2 << 30
	patchWorkers  = 4
	patchesAtOnce = 4
	statesAtOnce  = 8
	stateShare    = 3
	unknownBinary = 16 << 20
	resultsCredit = 1 << 20
	savedPrefix   = "v"
	comparedMark  = "compared"
)

// PatchLinks makes test binaries from the last full link of the same package instead of linking them again. Every patch starts
// from a full link, never from a patched binary, and whatever is unknown is linked in full.
type PatchLinks struct {
	PatchConfig
	// Dir keeps the saved links; Open sets it, and without it every link is a full one.
	Dir          string
	gate         chan struct{}
	mu           sync.Mutex
	jobs         []*LinkJob
	saves        []savedJob
	ahead        []savedJob
	held         int
	made, keeps  map[string]string
	puts         map[string][]string
	stamped      bool
	share        linkShare
	plannedLinks int
	later        int
	firstEdits   int
	saving       []*savingLinker
	noMemory     int
	refused      bool
	credit       int64
	sum          func(path string) (string, error)
	running      func()
}

type savedJob struct {
	SaveJob
	input linkInput
}

// SaveJob is what is left to do for a saved link once its linker has ended.
type SaveJob struct {
	Package, Slot, Dir string
	Modinfo            []byte
	Files              map[string]string
	// Again, when set, is the link to make for it: the run had no place for another linker that writes its state.
	Again *LinkAgain
}

// LinkAgain is a link with the state-saving linker after the run. Took is how long the run's own link was, Size that of its binary.
type LinkAgain struct {
	Linker    string
	Args, Env []string
	Paths     string
	// Ahead marks a package without an edit so far: those with one come first.
	Ahead bool
	Order int
	Took  time.Duration
	Size  int64
}

// Open keeps the saved links in dir, which has to be on the disk of the object cache because it holds its archives by hard
// links. The answer says why patched linking was turned off there, or is empty.
func (l *PatchLinks) Open(dir string) string {
	if l == nil || dir == "" {
		return ""
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return ""
	}
	if unlock, ok := tryLock(filepath.Join(dir, runLock), false); ok {
		l.running = unlock
	}
	l.Dir = dir
	dropOldQueues(dir)
	l.share = linkShare{dir, cmp.Or(l.Share, savedBytes)}
	l.share.begin()
	if l.Log != nil {
		said := filepath.Join(dir, saidFile)
		if b, err := readFile(said); err == nil {
			for line := range strings.Lines(string(b)) {
				l.Log("after the last run", strings.TrimSpace(line))
			}
			_ = os.Remove(said)
		}
	}
	return l.news()
}

// NewPatchLinks returns the patched linking of one run, or nil when it cannot work here.
func NewPatchLinks(c PatchConfig) *PatchLinks {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" || c.Linker == "" && c.Linkers == nil {
		return nil
	}
	return &PatchLinks{PatchConfig: c, gate: make(chan struct{}, max(1, min(patchesAtOnce, runtime.GOMAXPROCS(0)/2))), made: map[string]string{}, keeps: map[string]string{}, puts: map[string][]string{}, sum: rememberedSums()}
}

func (l *PatchLinks) unsaved(pkg, why string) error {
	l.note(pkg, "link not saved: "+why)
	return nil
}

func (l *PatchLinks) note(pkg, what string) {
	if debug.Enabled() {
		debug.Event("test.link", pkg, what)
	}
	if l.Log != nil {
		l.Log(pkg, what)
	}
}

// Otherwise says why pkg gets its test binary in another way than by a link of this build.
func (l *PatchLinks) Otherwise(pkg, why string) {
	if l != nil {
		l.note(pkg, why)
	}
}

type savedLink struct {
	Format  string
	Modinfo []byte
	Boot    string
	State   string
	Base    string
	Files   map[string]savedFile
}

type savedFile struct{ ID, Sum string }

func archiveIdentity(path string) (string, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s:%d", inode(fi), fi.Size()), nil
}

func fileIdentity(path string) (string, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s:%d:%d:%s", inode(fi), fi.Size(), fi.ModTime().UnixNano(), changeTime(fi)), nil
}

var bootID = sync.OnceValue(func() string {
	b, err := os.ReadFile("/proc/sys/kernel/random/boot_id")
	if err != nil {
		return ""
	}
	return string(bytes.TrimSpace(b))
})

func (l *PatchLinks) slot(pkg, linker, state string, args, env []string) (string, error) {
	stock, err := fileIdentity(linker)
	if err != nil {
		return "", err
	}
	own, err := fileIdentity(state)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00%s\x00%s %s\x00%s\x00%s\x00", savedFormat, pkg, linker, stock, own, strings.Join(args, "\x00"))
	for _, e := range env {
		if name, _, _ := strings.Cut(e, "="); slices.Contains(compileEnv, name) {
			fmt.Fprintf(h, "env %s\x00", e)
		}
	}
	return filepath.Join(l.Dir, hex.EncodeToString(h.Sum(nil)[:12])), nil
}

func saved(slot, modinfo string, files map[string]string, sum func(string) (string, error)) (dir string, changed map[string]string, reason string) {
	cur, err := readFile(filepath.Join(slot, "current"))
	if err != nil {
		return "", nil, "no saved link"
	}
	dir = filepath.Join(slot, filepath.Base(string(cur)))
	raw, err := readFile(filepath.Join(dir, "link.json"))
	if err != nil {
		return "", nil, "no saved link"
	}
	var s savedLink
	if err := json.Unmarshal(raw, &s); err != nil || s.Format != savedFormat {
		return "", nil, "saved link of another format"
	}
	if string(s.Modinfo) != modinfo {
		return "", nil, "build information changed"
	}
	if !s.untouched(dir) {
		if err := s.revive(dir, sum); err != nil {
			return "", nil, "saved link was damaged: " + err.Error()
		}
	}
	if len(s.Files) != len(files) {
		return "", nil, "other packages"
	}
	changed = map[string]string{}
	for pkg, f := range files {
		was, ok := s.Files[pkg]
		if !ok {
			return "", nil, "other packages"
		}
		id, err := archiveIdentity(f)
		if err != nil {
			return "", nil, err.Error()
		}
		if id == was.ID {
			continue
		}
		content, err := sum(f)
		if err != nil {
			return "", nil, err.Error()
		}
		if content != was.Sum {
			changed[pkg] = f
		}
	}
	return dir, changed, ""
}

func (s savedLink) untouched(dir string) bool {
	if s.Boot == "" || s.Boot != bootID() {
		return false
	}
	state, err := fileIdentity(filepath.Join(dir, "state"))
	base, err2 := fileIdentity(filepath.Join(dir, "base.test"))
	return err == nil && err2 == nil && state == s.State && base == s.Base
}

func (s *savedLink) revive(dir string, sum func(string) (string, error)) error {
	for i, pkg := range slices.Sorted(maps.Keys(s.Files)) {
		kept := filepath.Join(dir, strconv.Itoa(i)+".a")
		content, err := sum(kept)
		if err != nil {
			return err
		}
		if content != s.Files[pkg].Sum {
			return errors.New("an archive has changed")
		}
		id, err := archiveIdentity(kept)
		if err != nil {
			return err
		}
		s.Files[pkg] = savedFile{ID: id, Sum: content}
	}
	var err error
	if s.State, err = fileIdentity(filepath.Join(dir, "state")); err != nil {
		return err
	}
	if s.Base, err = fileIdentity(filepath.Join(dir, "base.test")); err != nil {
		return err
	}
	s.Boot = bootID()
	return s.write(dir)
}

func (s savedLink) write(dir string) error {
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, fmt.Sprintf(".link-%d.json", os.Getpid()))
	if err := writeFile(tmp, b); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, "link.json"))
}

type fullLink func(linker string, env []string, files map[string]string) error

type linkInput struct {
	pkg, linker, modinfo string
	files                map[string]string
	args, env            []string
	settled              func() error
	early                func(linker string, env []string, files map[string]string, locks []*os.File) error
	toolchain            linktool.Toolchain
	plain                bool
}

func (in linkInput) begin(full fullLink, linker string, env []string, files map[string]string, locks []*os.File) error {
	if in.early != nil {
		return in.early(linker, env, files, locks)
	}
	return full(linker, env, files)
}

func (in linkInput) sound() bool { return in.settled != nil && in.settled() == nil }

func (l *PatchLinks) link(ctx context.Context, in linkInput, binary string, full fullLink) error {
	if l.Dir == "" {
		return full(in.linker, in.env, in.files)
	}
	own := l.Linker
	if own == "" {
		if own = l.Linkers.Linker(in.toolchain); own == "" {
			l.note(in.pkg, "full link: the state-saving linker is not there")
			return full(in.linker, in.env, in.files)
		}
	}
	slot, err := l.slot(in.pkg, in.linker, own, in.args, in.env)
	version := ""
	if err == nil {
		version, err = l.version(own)
	}
	if err == nil && l.isOff(version) {
		err = errors.New("patched linking is off, a comparison differed")
	}
	if err != nil {
		l.note(in.pkg, "full link: "+err.Error())
		return full(in.linker, in.env, in.files)
	}
	start := l.Now()
	dir, changed, reason := saved(slot, in.modinfo, in.files, l.sum)
	var kinds []string
	if reason == "" {
		l.gate <- struct{}{}
		var err error
		kinds, err = relink.Patch(relink.Request{State: filepath.Join(dir, "state"), Base: filepath.Join(dir, "base.test"), Output: binary, Changed: changed, Workers: patchWorkers})
		<-l.gate
		if err != nil {
			reason = strings.TrimPrefix(err.Error(), "full link needed: ")
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if reason == "" {
		l.note(in.pkg, fmt.Sprintf("patched in %.1f ms", l.Now().Sub(start).Seconds()*1000))
		used := l.Now()
		_ = os.Chtimes(filepath.Join(slot, "current"), used, used)
		l.mark(in.pkg, version)
		l.choose(in, slot, dir, version, binary, kinds)
		return nil
	}
	l.note(in.pkg, "full link: "+reason)
	if !l.edited(slot) && !l.editedElsewhere(in.pkg) {
		return l.linkFirst(in, slot, own, binary, full)
	}
	return l.save(ctx, in, slot, own, version, binary, full)
}

func (l *PatchLinks) edited(slot string) bool {
	if err := os.MkdirAll(slot, 0o750); err != nil {
		return false
	}
	mark := filepath.Join(slot, "linked")
	if exists(mark) {
		if seen := filepath.Join(l.Dir, editsFile); !exists(seen) {
			_ = writeFile(seen, nil)
		}
		return true
	}
	_ = writeFile(mark, nil)
	return false
}

func (l *PatchLinks) editedElsewhere(pkg string) bool {
	if !l.Ahead && !l.Edited || l.Built == nil || !l.Built(pkg) {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.firstEdits++
	return l.firstEdits <= statesAtOnce
}

func (l *PatchLinks) known(version string, kinds []string) string {
	sum := sha256.Sum256([]byte(version + "\x00" + strings.Join(kinds, "\x00")))
	return filepath.Join(l.Dir, "kinds", hex.EncodeToString(sum[:12]))
}

func (l *PatchLinks) linkFirst(in linkInput, slot, linker, binary string, full fullLink) error {
	start := l.Now()
	if err := full(in.linker, in.env, in.files); err != nil {
		return err
	}
	took := l.Now().Sub(start)
	fi, err := os.Stat(binary)
	if err != nil {
		return nil
	}
	rememberSize(slot, fi.Size())
	if !l.savesAhead() {
		return nil
	}
	l.mu.Lock()
	l.held++
	enough := l.held > aheadHeld
	l.mu.Unlock()
	if enough {
		l.note(in.pkg, "link not saved ahead: enough others of this run")
		return nil
	}
	dir, err := os.MkdirTemp(slot, savedPrefix)
	if err != nil {
		l.note(in.pkg, "link not saved ahead: "+err.Error())
		return nil
	}
	caches, files := l.caches(), map[string]string{}
	for i, pkg := range slices.Sorted(maps.Keys(in.files)) {
		files[pkg] = in.files[pkg]
		if !lasts(in.files[pkg], caches) {
			files[pkg] = filepath.Join(dir, "held-"+strconv.Itoa(i)+".a")
			if err := os.Link(in.files[pkg], files[pkg]); err != nil {
				_ = os.RemoveAll(dir)
				l.note(in.pkg, "link not saved ahead: "+err.Error())
				return nil
			}
		}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.ahead = append(l.ahead, savedJob{SaveJob{Package: in.pkg, Slot: slot, Dir: dir, Modinfo: []byte(in.modinfo), Files: files, Again: &LinkAgain{Linker: linker, Args: in.args, Env: linkEnv(in.env), Paths: searchPaths(in.env), Ahead: true, Took: took, Size: fi.Size()}}, in})
	return nil
}

func lasts(file, caches string) bool {
	below, ok := strings.CutPrefix(file, caches)
	return ok && !strings.Contains(string(filepath.Separator)+below, string(filepath.Separator)+".")
}

func (l *PatchLinks) caches() string {
	dir := filepath.Dir(l.Dir)
	if filepath.Base(dir) == "vxtest" {
		dir = filepath.Dir(dir)
	}
	return dir + string(filepath.Separator)
}

func (l *PatchLinks) savesAhead() bool {
	return l.Ahead || l.Edited && exists(filepath.Join(l.Dir, editsFile))
}

func (l *PatchLinks) chooseAhead() []savedJob {
	recent := map[string]int64{}
	if l.Recent != nil {
		for _, j := range l.ahead {
			recent[j.Package] = l.Recent(j.Package).Unix() / 60
		}
	}
	slices.SortStableFunc(l.ahead, func(a, b savedJob) int {
		return cmp.Or(cmp.Compare(recent[b.Package], recent[a.Package]), cmp.Compare(a.Again.Took, b.Again.Took), strings.Compare(a.Package, b.Package))
	})
	var out []savedJob
	for _, j := range l.ahead {
		why := ""
		switch {
		case len(out) == aheadPerRun:
			why = "enough others of this run"
		case !roomFor(l.Dir, diskReserve):
			why = "the disk is almost full"
		case !j.input.sound():
			why = "its archives did not pass their check"
		case !l.take(stateShare * j.Again.Size):
			why = "no room for it"
		}
		var kept map[string]string
		if why == "" {
			var err error
			if kept, err = keepArchives(j.Dir, j.Files); err != nil {
				why = err.Error()
				l.share.correct(-stateShare * j.Again.Size)
			}
		}
		if why != "" {
			_ = os.RemoveAll(j.Dir)
			l.note(j.Package, "link not saved ahead: "+why)
			continue
		}
		held, _ := filepath.Glob(filepath.Join(j.Dir, "held-*.a"))
		for _, h := range held {
			_ = os.Remove(h)
		}
		j.Files, j.Again.Order = kept, len(out)
		out = append(out, j)
	}
	l.ahead = nil
	return out
}

func (l *PatchLinks) saveLater(in linkInput, slot, linker, binary string, full fullLink) error {
	start := l.Now()
	if err := full(in.linker, in.env, in.files); err != nil {
		return err
	}
	took := l.Now().Sub(start)
	fi, err := os.Stat(binary)
	l.mu.Lock()
	l.later++
	enough := l.later > laterPerRun
	l.mu.Unlock()
	if err != nil || enough || !l.plan(fi.Size()) {
		return l.unsaved(in.pkg, "no room for more in this run")
	}
	dir, err := os.MkdirTemp(slot, savedPrefix)
	if err != nil {
		return l.unsaved(in.pkg, err.Error())
	}
	kept, err := keepArchives(dir, in.files)
	if err != nil {
		_ = os.RemoveAll(dir)
		return l.unsaved(in.pkg, err.Error())
	}
	l.store(savedJob{SaveJob{Package: in.pkg, Slot: slot, Dir: dir, Modinfo: []byte(in.modinfo), Files: kept, Again: &LinkAgain{Linker: linker, Args: in.args, Env: linkEnv(in.env), Paths: searchPaths(in.env), Took: took, Size: fi.Size()}}, in})
	l.note(in.pkg, "link to be saved after the run")
	return nil
}

func (l *PatchLinks) store(j savedJob) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.saves = append(l.saves, j)
}

func keepArchives(dir string, files map[string]string) (map[string]string, error) {
	kept := map[string]string{}
	for i, pkg := range slices.Sorted(maps.Keys(files)) {
		kept[pkg] = filepath.Join(dir, strconv.Itoa(i)+".a")
		if err := os.Link(files[pkg], kept[pkg]); err != nil {
			return nil, err
		}
	}
	return kept, nil
}

func (l *PatchLinks) plan(binary int64) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.plannedLinks >= savesPerRun || !l.take(stateShare*binary) {
		return false
	}
	l.plannedLinks++
	return true
}

func (l *PatchLinks) take(bytes int64) bool {
	ok := l.share.take(bytes)
	l.refused = l.refused || !ok
	return ok
}

func binarySize(slot string) int64 {
	b, err := readFile(filepath.Join(slot, "linked"))
	n, err2 := strconv.ParseInt(string(b), 10, 64)
	if err != nil || err2 != nil || n <= 0 {
		return unknownBinary
	}
	return n
}

func rememberSize(slot string, bytes int64) {
	_ = writeFile(filepath.Join(slot, "linked"), strconv.AppendInt(nil, bytes, 10))
}

func (l *PatchLinks) writer() *os.File {
	for i := range max(1, min(statesAtOnce, runtime.GOMAXPROCS(0)/2)) {
		if f, ok := lockedFile(filepath.Join(l.Dir, fmt.Sprintf("writer-%d.lock", i)), true); ok {
			return f
		}
	}
	return nil
}

type savingLinker struct {
	need int64
	lock string
}

func (l *PatchLinks) memoryFor(need int64) (*savingLinker, bool) {
	mine := &savingLinker{need: need}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.Free != nil {
		others := int64(0)
		l.saving = slices.DeleteFunc(l.saving, func(s *savingLinker) bool {
			if s.lock != "" {
				if unlock, ended := tryLock(s.lock, true); ended {
					unlock()
					return true
				}
			}
			others += s.need
			return false
		})
		if free, known := l.Free(); known && free < need+others+linkReserve {
			l.noMemory++
			return nil, false
		}
	}
	l.saving = append(l.saving, mine)
	return mine, true
}

func (l *PatchLinks) linkerIn(s *savingLinker, lock string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if s.lock = lock; lock == "" {
		l.saving = slices.DeleteFunc(l.saving, func(o *savingLinker) bool { return o == s })
	}
}

func (l *PatchLinks) save(ctx context.Context, in linkInput, slot, linker, version, binary string, full fullLink) error {
	if !roomFor(l.Dir, diskReserve) {
		l.note(in.pkg, "link not saved: the disk is almost full")
		return full(in.linker, in.env, in.files)
	}
	writer := l.writer()
	if writer == nil {
		return l.saveLater(in, slot, linker, binary, full)
	}
	defer writer.Close()
	guess := binarySize(slot)
	mine, ok := l.memoryFor(linkNeed(guess))
	if !ok {
		l.note(in.pkg, "link not saved: too little memory")
		return full(in.linker, in.env, in.files)
	}
	holder := ""
	defer func() { l.linkerIn(mine, holder) }()
	if !l.plan(guess) {
		l.note(in.pkg, "link not saved: no room for more in this run")
		return full(in.linker, in.env, in.files)
	}
	dir, err := os.MkdirTemp(slot, savedPrefix)
	if err != nil {
		l.note(in.pkg, "link not saved: "+err.Error())
		return full(in.linker, in.env, in.files)
	}
	lost := func(why string) {
		_ = os.RemoveAll(dir)
		l.share.correct(-stateShare * guess)
		l.note(in.pkg, "link not saved: "+why)
	}
	kept, err := keepArchives(dir, in.files)
	if err != nil {
		lost(err.Error())
		return full(in.linker, in.env, in.files)
	}
	state := filepath.Join(dir, "state")
	alive, ok := lockedFile(filepath.Join(dir, linkerLock), true)
	if !ok {
		lost("no lock")
		return full(in.linker, in.env, in.files)
	}
	err = in.begin(full, linker, append(slices.Clone(in.env), "VXSTATE="+state), kept, []*os.File{alive, writer})
	_ = alive.Close()
	if err != nil {
		if ctx.Err() != nil {
			_ = os.RemoveAll(dir)
			return ctx.Err()
		}
		lost("the state-saving linker failed")
		_ = os.Remove(binary)
		return full(in.linker, in.env, in.files)
	}
	l.mark(in.pkg, version)
	holder = filepath.Join(dir, linkerLock)
	held := filepath.Join(dir, "made.test")
	herr := os.Link(binary, held)
	if herr != nil {
		lost(herr.Error())
		return nil
	}
	if fi, err := os.Stat(held); err == nil && fi.Size() != guess {
		l.share.correct(stateShare * (fi.Size() - guess))
		rememberSize(slot, fi.Size())
	}
	l.store(savedJob{SaveJob{Package: in.pkg, Slot: slot, Dir: dir, Modinfo: []byte(in.modinfo), Files: kept}, in})
	return nil
}

func (j SaveJob) finish(sum func(path string) (string, error)) error {
	why, err := readFile(filepath.Join(j.Dir, "state.no"))
	switch {
	case err == nil:
		err = errors.New(string(bytes.TrimSpace(why)))
	case !exists(filepath.Join(j.Dir, "state")):
		err = errors.New("the linker ended without a state")
	default:
		s := savedLink{Format: savedFormat, Modinfo: j.Modinfo, Boot: bootID(), Files: map[string]savedFile{}}
		held := filepath.Join(j.Dir, "made.test")
		if j.Again != nil {
			held = ""
		}
		err = s.finish(j.Slot, j.Dir, held, j.Files, sum)
	}
	if err != nil {
		_ = os.RemoveAll(j.Dir)
	}
	return err
}

func (s savedLink) finish(slot, dir, held string, kept map[string]string, sum func(path string) (string, error)) error {
	state, base := filepath.Join(dir, "state"), filepath.Join(dir, "base.test")
	if held != "" {
		if err := errors.Join(copyFile(held, base), os.Remove(held)); err != nil {
			return err
		}
	}
	for _, pkg := range slices.Sorted(maps.Keys(kept)) {
		id, err := archiveIdentity(kept[pkg])
		if err != nil {
			return err
		}
		content, err := sum(kept[pkg])
		if err != nil {
			return err
		}
		s.Files[pkg] = savedFile{ID: id, Sum: content}
	}
	var err error
	if s.State, err = fileIdentity(state); err != nil {
		return err
	}
	if s.Base, err = fileIdentity(base); err != nil {
		return err
	}
	if err := s.write(dir); err != nil {
		return err
	}
	name := filepath.Base(dir)
	old, _ := readFile(filepath.Join(slot, "current"))
	tmp := filepath.Join(slot, ".current-"+name)
	if err := writeFile(tmp, []byte(name)); err != nil {
		return err
	}
	if err := os.Rename(tmp, filepath.Join(slot, "current")); err != nil {
		return err
	}
	if len(old) > 0 && string(old) != name {
		return os.RemoveAll(filepath.Join(slot, filepath.Base(string(old))))
	}
	return nil
}

// LinkJob is the comparison of one patched binary with a full link, done by another process after the run.
type LinkJob struct {
	Package, Dir, Slot, Saved string
	// Links is the folder of the saved links, Version the code that made the binary.
	Links, Version string
	Linker         string
	// Env has only what linkEnv lets through, Paths is the sum of searchPaths: both are written to disk.
	Args, Env []string
	Paths     string
	Files     map[string]string
	Modinfo   []byte
	Kinds     []string
	Known     string
	// Keep and Keys name what becomes proven when the two binaries are equal: the place of the binary, and the results in Results.
	Keep, Results string
	Keys          []string
	input         linkInput
	rank          int
}

func (l *PatchLinks) check(in linkInput, slot, binary string) (*LinkJob, error) {
	dir, err := os.MkdirTemp(slot, ".job-")
	if err != nil {
		return nil, err
	}
	j := &LinkJob{Package: in.pkg, Dir: dir, Slot: slot, Linker: in.linker, Args: in.args, Env: linkEnv(in.env), Paths: searchPaths(in.env), Files: map[string]string{}, Modinfo: []byte(in.modinfo), input: in}
	for i, pkg := range slices.Sorted(maps.Keys(in.files)) {
		to := filepath.Join(dir, strconv.Itoa(i)+".a")
		if err := os.Link(in.files[pkg], to); err != nil {
			_ = os.RemoveAll(dir)
			return nil, err
		}
		j.Files[pkg] = to
	}
	if err := os.Link(binary, filepath.Join(dir, "made.test")); err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	return j, nil
}

func (l *PatchLinks) drop(pkg string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.jobs = slices.DeleteFunc(l.jobs, func(j *LinkJob) bool {
		if j.Package == pkg {
			_ = os.RemoveAll(j.Dir)
		}
		return j.Package == pkg
	})
	delete(l.made, pkg)
	delete(l.puts, pkg)
	delete(l.keeps, pkg)
}

func (l *PatchLinks) release() {
	if l.running != nil {
		l.running()
		l.running = nil
	}
}

// Finish leaves what remains to be done in the queue of the folder and asks start for the process that works on it. The run does not
// wait for any of it.
func (l *PatchLinks) Finish(results string, start func(links string) error) {
	if l == nil || l.Dir == "" {
		return
	}
	defer l.release()
	now := l.Now()
	put := func(pkg, dir string, q queued) {
		if err := enqueue(l.Dir, q, now); err != nil {
			_ = os.RemoveAll(dir)
			l.note(pkg, "nothing kept: "+err.Error())
		}
	}
	for _, j := range l.saves {
		if !j.input.sound() {
			_ = os.RemoveAll(j.Dir)
			continue
		}
		put(j.Package, j.Dir, queued{Save: &j.SaveJob})
	}
	for _, j := range l.settledJobs(results) {
		if len(waiting(l.Dir)) >= queueLimit {
			_ = os.RemoveAll(j.Dir)
			l.note(j.Package, "no comparison: enough others wait")
			continue
		}
		put(j.Package, j.Dir, queued{Compare: j})
	}
	for _, j := range l.chooseAhead() {
		put(j.Package, j.Dir, queued{Save: &j.SaveJob})
	}
	if l.noMemory > 0 {
		l.note("saved links", fmt.Sprintf("%d links not saved for want of memory", l.noMemory))
	}
	l.trimUnproved()
	l.saves, l.jobs = nil, nil
	if len(waiting(l.Dir)) == 0 && (!l.refused || !l.share.read().helps(now)) || workerRuns(l.Dir) {
		return
	}
	if err := start(l.Dir); err != nil {
		l.note("saved links", err.Error())
	}
}

func (in Instrument) plain() bool {
	return !in.Race && in.Cover == nil && !in.Fuzz && !in.KeepDebug && !in.Trimpath
}

func (in Instrument) patchable(l *PatchLinks) *PatchLinks {
	if !in.plain() {
		return nil
	}
	return l
}
