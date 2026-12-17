package build

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/test/relink"
)

const (
	unprovedDir = "unproved"
	offPrefix   = "off-"
	toldSuffix  = ".told"
)

func (l *PatchLinks) version(linker string) (string, error) {
	id, err := fileIdentity(linker)
	if err != nil {
		return "", err
	}
	at := sha256.Sum256([]byte(id))
	memo := filepath.Join(l.Dir, "linkers", hex.EncodeToString(at[:12]))
	content, err := readFile(memo)
	if err != nil || len(content) != 2*sha256.Size {
		sum, err := fileSum(linker)
		if err != nil {
			return "", err
		}
		content = []byte(sum)
		if os.MkdirAll(filepath.Dir(memo), 0o750) == nil {
			_ = writeFile(memo, content)
		}
	}
	sum := sha256.Sum256([]byte(savedFormat + "\x00" + relink.Version + "\x00" + Format + "\x00" + string(content)))
	return hex.EncodeToString(sum[:12]), nil
}

func (l *PatchLinks) isOff(version string) bool {
	return exists(filepath.Join(l.Dir, offPrefix+version))
}

func turnOff(dir, version, why string) {
	_ = writeFile(filepath.Join(dir, offPrefix+version), []byte(why+"\n"))
	_ = os.RemoveAll(filepath.Join(dir, unprovedDir, version))
}

func (l *PatchLinks) news() string {
	entries, err := os.ReadDir(l.Dir)
	if err != nil {
		return ""
	}
	var out []string
	for _, e := range entries {
		version, ok := strings.CutPrefix(e.Name(), offPrefix)
		if !ok || strings.HasSuffix(version, toldSuffix) {
			continue
		}
		_ = os.RemoveAll(filepath.Join(l.Dir, unprovedDir, version))
		told := filepath.Join(l.Dir, e.Name()+toldSuffix)
		if exists(told) {
			continue
		}
		if why, err := readFile(filepath.Join(l.Dir, e.Name())); err == nil && writeFile(told, nil) == nil {
			out = append(out, strings.TrimSpace(string(why)))
		}
	}
	return strings.Join(out, "; ")
}

func (l *PatchLinks) live() []string {
	entries, err := os.ReadDir(filepath.Join(l.Dir, unprovedDir))
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() && !l.isOff(e.Name()) {
			out = append(out, e.Name())
		}
	}
	return out
}

// BinaryDirs returns the folders of unproved test binaries that may still be used.
func (l *PatchLinks) BinaryDirs() []string {
	if l == nil || l.Dir == "" {
		return nil
	}
	var out []string
	for _, v := range l.live() {
		out = append(out, filepath.Join(l.Dir, unprovedDir, v, "bin"))
	}
	return out
}

// Took tells that the binary of pkg came from dir, one of BinaryDirs: what it does is as unproved as the binary.
func (l *PatchLinks) Took(pkg, dir string) { l.mark(pkg, filepath.Base(filepath.Dir(dir))) }

// Plain reports whether the test binary of pkg was linked in full, so that no saved link decides where it is kept.
func (l *PatchLinks) Plain(pkg string) bool { return l.unproved(pkg) == "" }

// BinaryDir returns the folder for the test binary of pkg, or nothing when it came from the toolchain's own linker. proven is
// where the binary goes once a comparison has confirmed it. Without room for its bytes it is not to be kept: the next run patches again.
func (l *PatchLinks) BinaryDir(pkg, proven string, bytes int64) (dir string, keep bool) {
	v := l.unproved(pkg)
	if v == "" {
		return "", true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.keeps[pkg] = proven
	if !l.take(bytes) {
		return "", false
	}
	return filepath.Join(l.Dir, unprovedDir, v, "bin"), true
}

func (l *PatchLinks) mark(pkg, version string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.made[pkg] = version
	if !l.stamped {
		l.stamped = true
		dir := filepath.Join(l.Dir, unprovedDir, version)
		if os.MkdirAll(dir, 0o750) == nil {
			_ = writeFile(filepath.Join(dir, "used"), nil)
		}
	}
}

func (l *PatchLinks) unproved(pkg string) string {
	if l == nil || l.Dir == "" {
		return ""
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.made[pkg]
}

// Results returns s with the unproved results added for reading.
func (l *PatchLinks) Results(s cache.Store) cache.Store {
	if l == nil || l.Dir == "" {
		return s
	}
	r := provenFirst{Store: s}
	for _, v := range l.live() {
		r.others = append(r.others, cache.Dir(filepath.Join(l.Dir, unprovedDir, v, "results")))
	}
	return r
}

type provenFirst struct {
	cache.Store
	others []cache.Store
}

func (r provenFirst) Get(k cache.Key) ([]byte, bool, error) {
	v, ok, err := r.Store.Get(k)
	for _, o := range r.others {
		if ok {
			break
		}
		if w, found, oerr := o.Get(k); oerr == nil && found {
			v, ok, err = w, true, nil
		}
	}
	return v, ok, err
}

// ResultsOf returns the store for the results of pkg: s, or the folder of unproved ones when no comparison covers its binary.
func (l *PatchLinks) ResultsOf(pkg string, s cache.Store) cache.Store {
	v := l.unproved(pkg)
	if v == "" {
		return s
	}
	return unprovedStore{Store: s, own: cache.Dir(filepath.Join(l.Dir, unprovedDir, v, "results")), pkg: pkg, links: l}
}

type unprovedStore struct {
	cache.Store
	own   cache.Dir
	pkg   string
	links *PatchLinks
}

func (u unprovedStore) Get(k cache.Key) ([]byte, bool, error) {
	if v, ok, err := u.own.Get(k); ok && err == nil {
		return v, true, nil
	}
	return u.Store.Get(k)
}

func (u unprovedStore) Put(k cache.Key, v []byte) error {
	l := u.links
	l.mu.Lock()
	if l.credit < int64(len(v)) {
		more := int64(len(v)) + resultsCredit
		if !l.take(more) {
			l.mu.Unlock()
			return nil
		}
		l.credit += more
	}
	l.credit -= int64(len(v))
	l.puts[u.pkg] = append(l.puts[u.pkg], k.String())
	l.mu.Unlock()
	return u.own.Put(k, v)
}

const (
	noCheck = iota
	checkTurn
	checkLink
	checkKinds
)

func (l *PatchLinks) rank(dir, known string) int {
	if l.Check == CheckNone {
		return noCheck
	}
	turn := l.turn()
	switch {
	case !exists(known):
		return checkKinds
	case !exists(filepath.Join(dir, comparedMark)):
		return checkLink
	case turn:
		return checkTurn
	}
	return noCheck
}

func (l *PatchLinks) turn() bool {
	f, err := openFile(filepath.Join(l.Dir, "patches"), os.O_WRONLY|os.O_CREATE|os.O_APPEND)
	if err != nil {
		return true
	}
	defer f.Close()
	if _, err := f.Write([]byte{'.'}); err != nil {
		return true
	}
	fi, err := f.Stat()
	if err != nil {
		return true
	}
	if fi.Size() >= checkEvery {
		_ = f.Truncate(0)
		return true
	}
	return false
}

func (l *PatchLinks) choose(in linkInput, slot, dir, version, binary string, kinds []string) {
	known := l.known(version, kinds)
	rank := l.rank(dir, known)
	l.mu.Lock()
	defer l.mu.Unlock()
	all := l.Check == CheckAll
	if !all && (rank == noCheck || len(l.jobs) > 0 && l.jobs[0].rank >= rank) {
		return
	}
	err := errors.New("no room for it")
	var job *LinkJob
	if fi, serr := os.Stat(binary); serr == nil && l.take(fi.Size()) {
		job, err = l.check(in, slot, binary)
	}
	if err != nil {
		if l.Log != nil {
			l.Log(in.pkg, "no comparison: "+err.Error())
		}
		return
	}
	job.Kinds, job.Known, job.Saved, job.Links, job.Version, job.rank = kinds, known, dir, l.Dir, version, rank
	if !all {
		for _, j := range l.jobs {
			_ = os.RemoveAll(j.Dir)
		}
		l.jobs = nil
	}
	l.jobs = append(l.jobs, job)
}

func (j *LinkJob) confirm(made string) error {
	from, to := cache.Dir(filepath.Join(j.Links, unprovedDir, j.Version, "results")), cache.Dir(j.Results)
	for _, name := range j.Keys {
		b, err := hex.DecodeString(name)
		if err != nil || len(b) != len(cache.Key{}) {
			return fmt.Errorf("bad result key %q", name)
		}
		k := cache.Key(b)
		v, ok, err := from.Get(k)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		if err := to.Put(k, v); err != nil {
			return err
		}
	}
	if os.MkdirAll(filepath.Dir(j.Known), 0o750) == nil {
		_ = writeFile(j.Known, []byte(strings.Join(j.Kinds, "\n")+"\n"))
	}
	_ = writeFile(filepath.Join(j.Saved, comparedMark), nil)
	if j.Keep == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(j.Keep), 0o750); err != nil {
		return err
	}
	return os.Rename(made, j.Keep)
}

func (l *PatchLinks) settledJobs(results string) []*LinkJob {
	var out []*LinkJob
	for _, j := range l.jobs {
		if !j.input.sound() {
			_ = os.RemoveAll(j.Dir)
			continue
		}
		j.Results, j.Keys, j.Keep = results, slices.Compact(slices.Sorted(slices.Values(l.puts[j.Package]))), l.keeps[j.Package]
		out = append(out, j)
	}
	return out
}

func (l *PatchLinks) trimUnproved() {
	now := l.Now()
	for _, v := range l.live() {
		dir := filepath.Join(l.Dir, unprovedDir, v)
		if fi, err := os.Stat(filepath.Join(dir, "used")); err != nil || now.Sub(fi.ModTime()) > savedUnused {
			_ = os.RemoveAll(dir)
		}
	}
}
