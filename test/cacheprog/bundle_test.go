package cacheprog_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/test/cacheprog"
)

type member struct {
	name string
	body []byte
	when time.Time
}

func name(kind string, id []byte) string {
	s := sha256.Sum256(append([]byte("gocacheprog-"+kind+":"), id...))
	h := hex.EncodeToString(s[:])
	return h[:2] + "/" + h
}

func sum(b []byte) []byte {
	s := sha256.Sum256(b)
	return s[:]
}

func metaOf(t *testing.T, output []byte, size int64) []byte {
	t.Helper()
	b, err := json.Marshal(struct {
		OutputID []byte    `json:"output_id"`
		Size     int64     `json:"size"`
		Time     time.Time `json:"time"`
	}{output, size, time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func entry(t *testing.T, action, body string) (action32 []byte, members []member) {
	t.Helper()
	action32 = sum([]byte(action))
	out := sum([]byte(body))
	return action32, []member{{name: name("body", out), body: []byte(body)}, {name: name("meta", action32), body: metaOf(t, out, int64(len(body)))}}
}

func bundleOf(t *testing.T, members ...member) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, m := range members {
		if err := tw.WriteHeader(&tar.Header{Name: m.name, Mode: 0o600, Size: int64(len(m.body)), Typeflag: tar.TypeReg, ModTime: m.when}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(m.body); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func lookup(t *testing.T, local cache.Dir, action []byte) reply {
	t.Helper()
	srv := &cacheprog.Server{Local: local, Now: time.Now}
	get := fmt.Sprintf(`{"ID":1,"Command":"get","ActionID":"%s"}`, base64.StdEncoding.EncodeToString(action))
	return session(t, srv, get, `{"ID":2,"Command":"close"}`)[1]
}

func TestBundleRoundTripServesTheEntries(t *testing.T) {
	src := cache.Dir(t.TempDir())
	var actions [][]byte
	for _, body := range []string{"alpha", "beta", ""} {
		a, ms := entry(t, "act-"+body, body)
		actions = append(actions, a)
		for _, m := range ms {
			var k cache.Key
			raw, _ := hex.DecodeString(m.name[3:])
			copy(k[:], raw)
			if err := src.Put(k, m.body); err != nil {
				t.Fatal(err)
			}
		}
	}
	var buf bytes.Buffer
	if n, err := cacheprog.Pack(src, &buf); err != nil || n != 6 {
		t.Fatalf("pack: %d entries, %v", n, err)
	}
	var again bytes.Buffer
	if _, err := cacheprog.Pack(src, &again); err != nil || !bytes.Equal(buf.Bytes(), again.Bytes()) {
		t.Fatalf("the same directory must pack to the same bytes: %v", err)
	}
	dst := cache.Dir(t.TempDir())
	st, err := cacheprog.Unpack(&buf, dst)
	if err != nil || st.Bodies != 3 || st.Metas != 3 || st.Dropped != 0 {
		t.Fatalf("unpack: %+v %v", st, err)
	}
	for i, body := range []string{"alpha", "beta", ""} {
		r := lookup(t, dst, actions[i])
		if got, err := os.ReadFile(r.DiskPath); r.Miss || err != nil || string(got) != body {
			t.Fatalf("%q after unpack: %+v %q %v", body, r, got, err)
		}
	}
}

func TestUnpackGivesEveryEntryAFreshModificationTime(t *testing.T) {
	old := time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)
	a, ms := entry(t, "act", "body")
	for i := range ms {
		ms[i].when = old
	}
	dst := cache.Dir(t.TempDir())
	before := time.Now().Add(-time.Minute)
	if _, err := cacheprog.Unpack(bytes.NewReader(bundleOf(t, ms...)), dst); err != nil {
		t.Fatal(err)
	}
	r := lookup(t, dst, a)
	if r.Miss {
		t.Fatal("entry missing")
	}
	files := 0
	if err := filepath.WalkDir(string(dst), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		files++
		info, err := d.Info()
		if err == nil && info.ModTime().Before(before) {
			t.Errorf("%s keeps the bundle's old time %s", p, info.ModTime())
		}
		return err
	}); err != nil || files != 2 {
		t.Fatalf("%d files: %v", files, err)
	}
}

func TestDamagedBundlesOnlyMiss(t *testing.T) {
	a, good := entry(t, "act", "payload")
	whole := bundleOf(t, good...)
	flipped := bytes.Clone(good[0].body)
	flipped[0] ^= 1
	_, other := entry(t, "act", "payload")
	other[0].body = flipped
	meta := good[1]
	cases := []struct {
		name   string
		bundle []byte
	}{
		{"truncated", whole[:len(whole)/2]},
		{"garbage", []byte("this is not a bundle")},
		{"empty", nil},
		{"path traversal", bundleOf(t, member{name: "../" + good[0].name, body: good[0].body}, meta)},
		{"absolute path", bundleOf(t, member{name: "/etc/" + good[0].name, body: good[0].body}, meta)},
		{"body that is not the hash of its name", bundleOf(t, other...)},
		{"entry without its body", bundleOf(t, meta)},
		{"entry that states another size", bundleOf(t, good[0], member{name: meta.name, body: metaOf(t, sum([]byte("payload")), 99)})},
		{"entry that names another body", bundleOf(t, good[0], member{name: meta.name, body: metaOf(t, sum([]byte("elsewhere")), 7)})},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dst := cache.Dir(t.TempDir())
			_, _ = cacheprog.Unpack(bytes.NewReader(c.bundle), dst)
			if r := lookup(t, dst, a); !r.Miss {
				t.Fatalf("a damaged bundle must leave a miss, got %+v", r)
			}
		})
	}
}

func TestMismatchedAndDamagedBundlesBuildTheSameProgram(t *testing.T) {
	if testing.Short() {
		t.Skip("builds vxtest and compiles the runtime four times")
	}
	vxtest := filepath.Join(t.TempDir(), "vxtest")
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", vxtest, "github.com/versatile-sh/vxc/test/cmd/vxtest").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	mod := t.TempDir()
	for n, body := range map[string]string{"go.mod": "module example.com/g\n\ngo 1.22\n", "main.go": "package main\n\nfunc main() { println(\"hi\") }\n"} {
		if err := os.WriteFile(filepath.Join(mod, n), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	build := func(prog cache.Dir, flags ...string) []byte {
		out := filepath.Join(t.TempDir(), "g")
		cmd := exec.CommandContext(t.Context(), "go", append([]string{"build", "-o", out}, append(flags, ".")...)...)
		cmd.Dir = mod
		cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-trimpath", "GOCACHE="+t.TempDir(), "VXTEST_REMOTE=", "GOCACHEPROG="+vxtest+" cacheprog -dir "+string(prog))
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, b)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	wantDir := cache.Dir(t.TempDir())
	want := build(wantDir)
	var matching bytes.Buffer
	if _, err := cacheprog.Pack(wantDir, &matching); err != nil {
		t.Fatal(err)
	}
	seeded := cache.Dir(t.TempDir())
	if got := build(seeded, "-gcflags=all=-N"); bytes.Equal(got, want) {
		t.Fatal("the seed build must differ from the default build, or the test proves nothing")
	}
	var packed bytes.Buffer
	if n, err := cacheprog.Pack(seeded, &packed); err != nil || n == 0 {
		t.Fatalf("pack: %d %v", n, err)
	}
	damaged := bytes.Clone(packed.Bytes())
	for i := len(damaged) / 3; i < len(damaged); i += len(damaged) / 50 {
		damaged[i] ^= 0xff
	}
	for name, bundle := range map[string][]byte{"matching": matching.Bytes(), "mismatched": packed.Bytes(), "damaged": damaged} {
		dst := cache.Dir(t.TempDir())
		_, _ = cacheprog.Unpack(bytes.NewReader(bundle), dst)
		if got := build(dst); !bytes.Equal(got, want) {
			t.Errorf("a %s bundle changed the built program", name)
		}
	}
}

func TestBombBundlesAreRefusedAndLeaveNoPartialStore(t *testing.T) {
	_, good := entry(t, "act", "payload")
	var many []member
	many = append(many, good...)
	for i := 0; i < 16384; i++ {
		body := fmt.Sprintf("filler %d", i)
		many = append(many, member{name: name("body", sum([]byte(body))), body: []byte(body)})
	}
	var metas []member
	metas = append(metas, good[0])
	for i := 0; i < 8200; i++ {
		id := sum([]byte(fmt.Sprintf("o%d", i)))
		metas = append(metas, member{name: name("meta", sum([]byte(fmt.Sprintf("a%d", i)))), body: metaOf(t, id, 1)})
	}
	cases := map[string][]byte{
		"too many entries": bundleOf(t, many...),
		"too many metas":   bundleOf(t, metas...),
	}
	for label, bundle := range cases {
		t.Run(label, func(t *testing.T) {
			dst := cache.Dir(t.TempDir())
			if _, err := cacheprog.Unpack(bytes.NewReader(bundle), dst); !errors.Is(err, cacheprog.ErrTooLarge) {
				t.Fatalf("err = %v, want ErrTooLarge", err)
			}
			left := 0
			if err := filepath.WalkDir(string(dst), func(p string, d os.DirEntry, err error) error {
				if err == nil && !d.IsDir() {
					left++
				}
				return err
			}); err != nil || left != 0 {
				t.Fatalf("%d files left after a refused bundle: %v", left, err)
			}
		})
	}
}

func TestFailedUnpackLeavesTheStoreAsItWas(t *testing.T) {
	_, good := entry(t, "act", "payload")
	whole := bundleOf(t, good...)
	dst := cache.Dir(t.TempDir())
	if _, err := cacheprog.Unpack(bytes.NewReader(whole[:len(whole)-8]), dst); err == nil {
		t.Fatal("a truncated bundle must fail")
	}
	entries, err := os.ReadDir(string(dst))
	if err != nil || len(entries) != 0 {
		t.Fatalf("store holds %v after a failed unpack: %v", entries, err)
	}
}
