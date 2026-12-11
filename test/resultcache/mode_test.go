package resultcache

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInputHashIgnoresPermissionBitsGitDoesNotKeep(t *testing.T) {
	root := t.TempDir()
	file, dir := filepath.Join(root, "in.txt"), filepath.Join(root, "d")
	if err := os.WriteFile(file, []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	s := Results{Root: root}
	hash := func(in Input) string {
		t.Helper()
		v, err := s.hashInput(in)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	inputs := []Input{{Op: "open", Name: "in.txt"}, {Op: "stat", Name: "in.txt"}, {Op: "open", Name: "d"}, {Op: "stat", Name: "d"}}
	chmod := func(file, dir os.FileMode) {
		t.Helper()
		if err := os.Chmod(filepath.Join(root, "in.txt"), file); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(filepath.Join(root, "d"), dir); err != nil {
			t.Fatal(err)
		}
	}
	chmod(0o644, 0o755)
	umask022 := make([]string, len(inputs))
	for i, in := range inputs {
		umask022[i] = hash(in)
	}
	chmod(0o664, 0o775)
	for i, in := range inputs {
		if got := hash(in); got != umask022[i] {
			t.Errorf("%s %s: a clone under umask 002 hashes differently from one under umask 022", in.Op, in.Name)
		}
	}
	chmod(0o755, 0o755)
	if hash(inputs[0]) == umask022[0] {
		t.Error("the executable bit of an opened file must change its hash")
	}
}
