package app

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/versatile-sh/vxc/kit/debug"
	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/cost"
	"github.com/versatile-sh/vxc/test/recovery"
	"github.com/versatile-sh/vxc/test/resultcache"
)

const (
	firstLook   = time.Second
	keepWorkers = 8
)

type steady struct {
	changed []func([]*load.Package) []*load.Package
	mains   map[*load.Package]*load.Package
	sources []*load.Package
	folders *resultcache.FileHashes
	byDir   map[string][]*load.Package
	byGo    atomic.Bool

	mu    sync.Mutex
	from  time.Time
	next  time.Time
	at    time.Time
	done  bool
	moved map[*load.Package]time.Time
	held  []*hold
	looks int
	began map[string]testStart
	early []*load.Package
}

type testStart struct {
	at         time.Time
	own, embed bool
}

type hold struct {
	s            *steady
	p            *load.Package
	built        time.Time
	mu           sync.Mutex
	wait         []func()
	listed       bool
	judged       bool
	failedBefore string
	moved        bool
	early        bool
}

func newSteady(folders *resultcache.FileHashes, changed []func([]*load.Package) []*load.Package, all, built []*load.Package, now time.Time) *steady {
	s := &steady{folders: folders, changed: changed, mains: map[*load.Package]*load.Package{}, byDir: map[string][]*load.Package{}, began: map[string]testStart{}, from: now, next: now.Add(firstLook)}
	byPath := map[string]*load.Package{}
	for _, p := range built {
		byPath[p.ImportPath+".test"] = p
	}
	seen := map[*load.Package]bool{}
	var walk func(q *load.Package)
	walk = func(q *load.Package) {
		for _, i := range q.Imported {
			if !i.Standard && !seen[i] {
				seen[i] = true
				s.sources = append(s.sources, i)
				walk(i)
			}
		}
	}
	for _, m := range testMains(all, built) {
		s.mains[byPath[m.ImportPath]] = m
		walk(m)
	}
	for _, q := range s.sources {
		s.byDir[q.Dir] = append(s.byDir[q.Dir], q)
	}
	return s
}

func (s *steady) testBegins(p *load.Package) {
	pkgs := s.byDir[p.Dir]
	if len(pkgs) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.began[p.Dir]; ok || s.done {
		return
	}
	own, embed := s.folders.FoldersMoved(pkgs)
	s.began[p.Dir] = testStart{at: time.Now(), own: own, embed: embed}
}

func (s *steady) hold(p *load.Package, built bool, now time.Time) *hold {
	h := &hold{s: s, p: p, built: now, judged: !built}
	if built {
		h.early = s.folders.OwnFoldersMoved(s.closure(p))
	}
	return h
}

func (s *steady) closure(p *load.Package) []*load.Package {
	m, ok := s.mains[p]
	if !ok {
		return nil
	}
	var out []*load.Package
	seen := map[*load.Package]bool{}
	var walk func(q *load.Package)
	walk = func(q *load.Package) {
		for _, i := range q.Imported {
			if !i.Standard && !seen[i] {
				seen[i] = true
				out = append(out, i)
				walk(i)
			}
		}
	}
	walk(m)
	return out
}

func (h *hold) store(f func()) {
	h.s.judge(h)
	h.mu.Lock()
	defer h.mu.Unlock()
	h.wait = append(h.wait, f)
	h.drain()
}

func (h *hold) drain() {
	if !h.judged {
		return
	}
	wait := h.wait
	h.wait = nil
	for _, f := range wait {
		if !h.moved {
			f()
		}
	}
}

func (h *hold) forgetFailure(book *cost.Book) {
	if h == nil {
		return
	}
	h.s.judge(h)
	h.mu.Lock()
	defer h.mu.Unlock()
	if e, ok := book.Get(h.p.ImportPath); ok && h.moved && e.FailedKey != h.failedBefore {
		e.FailedKey = h.failedBefore
		book.Record(h.p.ImportPath, e)
	}
}

func (s *steady) judge(h *hold) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.judged {
		return
	}
	if now := time.Now(); !s.done && !s.at.After(h.built) && now.After(s.next) {
		s.look(now)
		s.next = now.Add(now.Sub(s.from))
	}
	if s.done || s.at.After(h.built) {
		h.judged, h.moved = true, h.early && s.byGo.Load() || s.touches(h.p, h.built)
		return
	}
	if !h.listed {
		h.listed = true
		s.held = append(s.held, h)
	}
}

func (s *steady) look(now time.Time) {
	s.at, s.looks = now, s.looks+1
	s.moved = map[*load.Package]time.Time{}
	for dir, pkgs := range s.byDir {
		_, embed := s.folders.FoldersMoved(pkgs)
		if !embed {
			continue
		}
		start, tested := s.began[dir]
		if tested && !start.embed {
			s.mark(pkgs, start.at)
		} else {
			s.mark(pkgs, time.Time{})
		}
	}
	s.mark(s.early, time.Time{})
	for _, changed := range s.changed {
		s.mark(changed(s.sources), time.Time{})
	}
}

func (s *steady) builtFrom(from time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.early = s.folders.ChangedSince(s.sources, from)
}

func (s *steady) mark(pkgs []*load.Package, from time.Time) {
	for _, p := range pkgs {
		s.moved[p] = from
	}
}

func (s *steady) touches(p *load.Package, built time.Time) bool {
	if len(s.moved) == 0 {
		return false
	}
	seen := map[*load.Package]bool{}
	var walk func(q *load.Package) bool
	walk = func(q *load.Package) bool {
		for _, i := range q.Imported {
			if i.Standard || seen[i] {
				continue
			}
			seen[i] = true
			if from, ok := s.moved[i]; ok && built.After(from) || walk(i) {
				return true
			}
		}
		return false
	}
	m, ok := s.mains[p]
	hit := ok && walk(m)
	if !hit {
		return false
	}
	if debug.Enabled() {
		debug.Event("test.result", "not stored", "a source of "+p.ImportPath+" changed while it was built")
	}
	return true
}

func (s *steady) finish(ctx context.Context) {
	s.mu.Lock()
	if !s.done && len(s.mains) > 0 {
		s.look(time.Now())
	}
	s.done = true
	held := s.held
	s.held = nil
	s.mu.Unlock()
	var wg sync.WaitGroup
	slots := make(chan struct{}, keepWorkers)
	for _, h := range held {
		slots <- struct{}{}
		wg.Go(func() {
			defer recovery.Done(ctx, func() { <-slots })
			s.judge(h)
			h.mu.Lock()
			defer h.mu.Unlock()
			h.drain()
		})
	}
	wg.Wait()
}
