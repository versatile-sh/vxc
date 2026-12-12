package build

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAHitRenewsItsEntryAndTrimDropsWhatWentUnused(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	now := start
	o := NewObjects(t.TempDir(), func() time.Time { return now })
	slot := o.slot("example.com/m/p", "example.com/m/p")
	if err := os.MkdirAll(slot, 0o750); err != nil {
		t.Fatal(err)
	}
	write := func(name string, at time.Time) string {
		p := filepath.Join(slot, name)
		if err := os.WriteFile(p, []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
		return p
	}
	used := write("used.a", start)
	unused := write("unused.a", start)
	tmp := write(".tmp-1", start)
	now = start.Add(4 * 24 * time.Hour)
	if !o.take(slot, "used", filepath.Join(t.TempDir(), "out.a")) {
		t.Fatal("take missed an entry that is there")
	}
	now = start.Add(6 * 24 * time.Hour)
	o.trimOld()
	for p, kept := range map[string]bool{used: true, unused: false, tmp: false} {
		if _, err := os.Stat(p); (err == nil) != kept {
			t.Errorf("%s: kept %v, want %v", filepath.Base(p), err == nil, kept)
		}
	}
	write("late.a", start)
	o.trimOld()
	if _, err := os.Stat(filepath.Join(slot, "late.a")); err != nil {
		t.Error("a second trim within a day ran again")
	}
}

func TestObjectsAreUsedOnlyWhenNoProfileCanApply(t *testing.T) {
	plain, withProfile := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(withProfile, "default.pgo"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cover := Cover{}
	for name, tc := range map[string]struct {
		in   Instrument
		dir  string
		want bool
	}{
		"no flags, no profile":          {Instrument{}, plain, true},
		"no flags, default.pgo present": {Instrument{}, withProfile, false},
		"pgo off, default.pgo present":  {Instrument{PGO: "off"}, withProfile, true},
		"pgo auto":                      {Instrument{PGO: "auto"}, plain, false},
		"pgo file":                      {Instrument{PGO: "/p/cpu.pprof"}, plain, false},
		"cover":                         {Instrument{Cover: &cover}, plain, false},
		"fuzz":                          {Instrument{Fuzz: true}, plain, false},
	} {
		if got := tc.in.objectsUsable(tc.dir); got != tc.want {
			t.Errorf("%s: got %v, want %v", name, got, tc.want)
		}
	}
}
