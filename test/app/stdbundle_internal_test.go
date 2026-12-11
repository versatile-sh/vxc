package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/test/cacheprog"
)

func TestStdKeyFollowsWhatChangesTheStandardLibraryBuild(t *testing.T) {
	base := map[string]string{"GOVERSION": "go1.27.3", "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "1", "GOFLAGS": "-trimpath"}
	with := func(k, v string) map[string]string {
		env := map[string]string{}
		for n, x := range base {
			env[n] = x
		}
		env[k] = v
		return env
	}
	same := []map[string]string{base, with("GOFLAGS", "-trimpath -trimpath"), with("GOFLAGS", "-trimpath -mod=mod -count=1 -v"), with("GOROOT", "/elsewhere")}
	for _, env := range same {
		if stdKey(env) != stdKey(base) {
			t.Errorf("%v must share the bundle of %v", env, base)
		}
	}
	for k, v := range map[string]string{"GOVERSION": "go1.27.4", "GOOS": "darwin", "GOARCH": "arm64", "GOAMD64": "v3", "CGO_ENABLED": "0", "GOFLAGS": "-race", "GOEXPERIMENT": "synctest", "CC": "clang", "CXX": "clang++", "CGO_CFLAGS": "-O3", "CGO_LDFLAGS": "-s"} {
		if stdKey(with(k, v)) == stdKey(base) {
			t.Errorf("%s=%s must not share the bundle of %v", k, v, base)
		}
	}
}

type stdRemote struct {
	gets  atomic.Int32
	store *cache.Memory
	srv   *httptest.Server
}

func (r *stdRemote) put(t *testing.T, k cache.Key, v []byte) {
	t.Helper()
	rs, err := cache.OpenRemote(r.srv.URL, nil, cache.Context{Context: context.Background, Clock: time.Now})
	if err == nil {
		err = rs.Put(k, v)
	}
	if err != nil {
		t.Fatal(err)
	}
}

func newStdRemote(t *testing.T) *stdRemote {
	t.Helper()
	r := &stdRemote{store: cache.NewMemory()}
	h := cache.Handler(r.store)
	r.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method == http.MethodGet {
			r.gets.Add(1)
		}
		h.ServeHTTP(w, req)
	}))
	t.Cleanup(r.srv.Close)
	return r
}

func hashName(kind string, id []byte) cache.Key {
	return sha256.Sum256(append([]byte("gocacheprog-"+kind+":"), id...))
}

func stdBundleBytes(t *testing.T) (bundle []byte, action []byte) {
	t.Helper()
	src := cache.Dir(t.TempDir())
	body := []byte("compiled package")
	out := sha256.Sum256(body)
	action = []byte("action of a std package")
	m, err := json.Marshal(map[string]any{"output_id": out[:], "size": len(body), "time": time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if err := src.Put(hashName("body", out[:]), body); err != nil {
		t.Fatal(err)
	}
	if err := src.Put(hashName("meta", action), m); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if _, err := cacheprog.Pack(src, &buf); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes(), action
}

func stdBundleKey(t *testing.T, dir string) cache.Key {
	t.Helper()
	env, err := goEnvJSON(t.Context(), dir, os.Environ())
	if err != nil {
		t.Fatal(err)
	}
	return stdKey(env)
}

func TestStdBundleInstallsOnceAndOnlyWhatIsSound(t *testing.T) {
	good, action := stdBundleBytes(t)
	dir := t.TempDir()
	key := stdBundleKey(t, dir)
	remoteOf := func(r *stdRemote, cacheDir string) options {
		return options{remote: r.srv.URL, cache: cacheDir}
	}
	installed := func(o options) bool {
		_, ok, _ := cache.Dir(goCacheDir(o.cacheRoot())).Get(hashName("meta", action))
		return ok
	}

	t.Run("a sound bundle is fetched once and its entries are served", func(t *testing.T) {
		r := newStdRemote(t)
		r.put(t, key, good)
		o := remoteOf(r, filepath.Join(t.TempDir(), "cache"))
		for range 2 {
			if note := installStdBundle(t.Context(), dir, o, false); note != "" {
				t.Fatalf("note %q", note)
			}
		}
		if !installed(o) || r.gets.Load() != 1 {
			t.Fatalf("installed %v after %d fetches, want true after 1", installed(o), r.gets.Load())
		}
	})
	t.Run("a damaged bundle installs nothing and says so once", func(t *testing.T) {
		r := newStdRemote(t)
		r.put(t, key, good[:len(good)/2])
		o := remoteOf(r, filepath.Join(t.TempDir(), "cache"))
		if note := installStdBundle(t.Context(), dir, o, false); !strings.Contains(note, "damaged") || installed(o) {
			t.Fatalf("note %q, installed %v", note, installed(o))
		}
	})
	t.Run("a bundle over the size cap installs nothing", func(t *testing.T) {
		r := newStdRemote(t)
		r.put(t, key, make([]byte, stdBundleMaxSize+1))
		o := remoteOf(r, filepath.Join(t.TempDir(), "cache"))
		if note := installStdBundle(t.Context(), dir, o, false); !strings.Contains(note, "over the") || installed(o) {
			t.Fatalf("note %q, installed %v", note, installed(o))
		}
	})
	t.Run("no bundle is a quiet miss", func(t *testing.T) {
		r := newStdRemote(t)
		o := remoteOf(r, filepath.Join(t.TempDir(), "cache"))
		if note := installStdBundle(t.Context(), dir, o, false); note != "" || installed(o) {
			t.Fatalf("note %q, installed %v", note, installed(o))
		}
	})
	t.Run("an unreachable remote costs one note", func(t *testing.T) {
		r := newStdRemote(t)
		r.srv.Close()
		o := remoteOf(r, filepath.Join(t.TempDir(), "cache"))
		if note := installStdBundle(t.Context(), dir, o, false); !strings.Contains(note, "not fetched") {
			t.Fatalf("note %q", note)
		}
	})
}

func TestStdBundleWaitIsBoundedAndNilSafe(t *testing.T) {
	var none *stdBundle
	none.wait(os.Stderr)
	none.stop(os.Stderr)
	if b := startStdBundle(context.Background(), t.TempDir(), options{}); b != nil {
		t.Fatal("no remote must start nothing")
	}
	if b := startStdBundle(context.Background(), t.TempDir(), options{remote: "http://127.0.0.1:1/x", dry: true}); b != nil {
		t.Fatal("a dry run must start nothing")
	}
	t.Setenv(StdBundleEnv, "off")
	if b := startStdBundle(context.Background(), t.TempDir(), options{remote: "http://127.0.0.1:1/x"}); b != nil {
		t.Fatal("off must start nothing")
	}
}
