package cache_test

import (
	"crypto/sha256"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
)

func key(s string) cache.Key { return cache.Key(sha256.Sum256([]byte(s))) }

func TestHTTPStoreTalksToTheHandler(t *testing.T) {
	srv := httptest.NewServer(cache.Handler(cache.Dir(t.TempDir())))
	defer srv.Close()
	s := cache.Verified{Store: cache.HTTP{Base: srv.URL + "/team/", Client: srv.Client(), Context: t.Context}}
	if _, ok, err := s.Get(key("a")); ok || err != nil {
		t.Fatalf("empty remote: ok=%v err=%v", ok, err)
	}
	if err := s.Put(key("a"), []byte("value")); err != nil {
		t.Fatal(err)
	}
	if v, ok, err := s.Get(key("a")); !ok || err != nil || string(v) != "value" {
		t.Fatalf("Get = %q %v %v", v, ok, err)
	}
}

func TestVerifiedRejectsBytesThatChanged(t *testing.T) {
	m := cache.NewMemory()
	if err := (cache.Verified{Store: m}).Put(key("a"), []byte("value")); err != nil {
		t.Fatal(err)
	}
	raw, _, _ := m.Get(key("a"))
	raw[len(raw)-1] ^= 1
	if _, ok, err := (cache.Verified{Store: m}).Get(key("a")); ok || !errors.Is(err, cache.ErrCorrupt) {
		t.Fatalf("tampered entry: ok=%v err=%v", ok, err)
	}
}

func TestVerifiedRejectsTheBytesOfAnotherKey(t *testing.T) {
	m := cache.NewMemory()
	v := cache.Verified{Store: m}
	if err := v.Put(key("a"), []byte("value")); err != nil {
		t.Fatal(err)
	}
	raw, _, _ := m.Get(key("a"))
	if err := m.Put(key("b"), raw); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := v.Get(key("b")); ok || !errors.Is(err, cache.ErrCorrupt) {
		t.Fatalf("entry under another key: ok=%v err=%v", ok, err)
	}
}

func TestTolerantTreatsACorruptEntryAsAMissAndKeepsGoing(t *testing.T) {
	m := cache.NewMemory()
	v := cache.Verified{Store: m}
	if err := v.Put(key("good"), []byte("ok")); err != nil {
		t.Fatal(err)
	}
	if err := m.Put(key("bad"), []byte("short")); err != nil {
		t.Fatal(err)
	}
	tol := cache.NewTolerant(v)
	if _, ok, err := tol.Get(key("bad")); ok || err != nil {
		t.Fatalf("corrupt entry: ok=%v err=%v", ok, err)
	}
	if got, ok, _ := tol.Get(key("good")); !ok || string(got) != "ok" || tol.Err() != nil {
		t.Fatalf("a corrupt entry stopped the store: got %q ok=%v err=%v", got, ok, tol.Err())
	}
}

func TestTolerantStopsAfterTheFirstFailure(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		http.Error(w, "down", http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	s := cache.NewTolerant(cache.HTTP{Base: srv.URL, Client: srv.Client(), Context: t.Context})
	for range 3 {
		if _, ok, err := s.Get(key("a")); ok || err != nil {
			t.Fatalf("Get through a failed store: ok=%v err=%v", ok, err)
		}
		if err := s.Put(key("a"), nil); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 1 || s.Err() == nil {
		t.Fatalf("%d calls to the failing store, err %v; want 1 and the error", calls, s.Err())
	}
}

func TestS3SignsWithTheVersion4Headers(t *testing.T) {
	r, err := http.NewRequest(http.MethodGet, "https://examplebucket.s3.amazonaws.com/test.txt", nil)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC)
	if err := (cache.S3{AccessKey: "AKIAIOSFODNN7EXAMPLE", SecretKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", Region: "us-east-1"}).Sign(r, nil, now); err != nil {
		t.Fatal(err)
	}
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "AWS4-HMAC-SHA256 Credential=AKIAIOSFODNN7EXAMPLE/20130524/us-east-1/s3/aws4_request, SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature=") {
		t.Fatalf("Authorization = %s", auth)
	}
}

func TestAuthorizedRefusesAMissingOrWrongToken(t *testing.T) {
	srv := httptest.NewServer(cache.Authorized("s3cret", cache.Handler(cache.Dir(t.TempDir()))))
	defer srv.Close()
	for _, signer := range []cache.Signer{nil, cache.Bearer{Token: "wrong"}, cache.Bearer{Token: "s3cre"}} {
		s := cache.HTTP{Base: srv.URL, Client: srv.Client(), Signer: signer, Context: t.Context}
		if err := s.Put(key("a"), []byte("poison")); err == nil || !strings.Contains(err.Error(), "401") {
			t.Fatalf("PUT with %v: %v, want 401", signer, err)
		}
		if _, ok, err := s.Get(key("a")); ok || err == nil || !strings.Contains(err.Error(), "401") {
			t.Fatalf("GET with %v: ok=%v err=%v, want 401", signer, ok, err)
		}
	}
	s, err := cache.OpenRemote(srv.URL+"/team", []string{cache.TokenEnv + "=s3cret"}, cache.Context{Context: t.Context})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Put(key("a"), []byte("value")); err != nil {
		t.Fatal(err)
	}
	if v, ok, err := s.Get(key("a")); !ok || err != nil || string(v) != "value" {
		t.Fatalf("GET with the token = %q %v %v", v, ok, err)
	}
}

func TestReadOnlyClientNeverPuts(t *testing.T) {
	methods := map[string]int{}
	var mu sync.Mutex
	h := cache.Handler(cache.Dir(t.TempDir()))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		methods[r.Method]++
		mu.Unlock()
		h.ServeHTTP(w, r)
	}))
	defer srv.Close()
	for _, v := range []string{"1", "true"} {
		s, err := cache.OpenRemote(srv.URL, []string{cache.ReadOnlyEnv + "=" + v}, cache.Context{Context: t.Context})
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Put(key("a"), []byte("value")); err != nil {
			t.Fatal(err)
		}
		if _, ok, err := s.Get(key("a")); ok || err != nil {
			t.Fatalf("GET after a read-only PUT: ok=%v err=%v", ok, err)
		}
	}
	if methods[http.MethodPut] != 0 || methods[http.MethodGet] != 2 {
		t.Fatalf("requests %v, want 2 GET and no PUT", methods)
	}
}

func TestS3SignsTheSessionToken(t *testing.T) {
	var got http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Clone()
		http.NotFound(w, r)
	}))
	defer srv.Close()
	env := []string{"AWS_ACCESS_KEY_ID=AKID", "AWS_SECRET_ACCESS_KEY=secret", "AWS_SESSION_TOKEN=session-token", "AWS_ENDPOINT_URL=" + srv.URL}
	s, err := cache.OpenRemote("s3://bucket/prefix", env, cache.Context{Context: t.Context, Clock: time.Now})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Get(key("a")); err != nil {
		t.Fatal(err)
	}
	if got.Get("X-Amz-Security-Token") != "session-token" {
		t.Fatalf("x-amz-security-token = %q", got.Get("X-Amz-Security-Token"))
	}
	if auth := got.Get("Authorization"); !strings.Contains(auth, "SignedHeaders=host;x-amz-content-sha256;x-amz-date;x-amz-security-token,") {
		t.Fatalf("Authorization = %s", auth)
	}
}

func TestAuthorizedTakesTheSchemeInAnyCase(t *testing.T) {
	h := cache.Authorized("s3cret", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	for header, want := range map[string]int{
		"Bearer s3cret": http.StatusNoContent,
		"bearer s3cret": http.StatusNoContent,
		"BEARER s3cret": http.StatusNoContent,
		"Basic s3cret":  http.StatusUnauthorized,
		"Bearer s3cre":  http.StatusUnauthorized,
		"s3cret":        http.StatusUnauthorized,
		"":              http.StatusUnauthorized,
	} {
		r := httptest.NewRequest(http.MethodGet, "/"+strings.Repeat("a", 64), nil)
		if header != "" {
			r.Header.Set("Authorization", header)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("Authorization %q: %d, want %d", header, w.Code, want)
		}
	}
}

func TestLoopbackResolvesNames(t *testing.T) {
	for host, want := range map[string]bool{"127.0.0.1": true, "::1": true, "localhost": true, "0.0.0.0": false, "10.0.0.5": false, "": false, "no-such-host.invalid": false} {
		if got := cache.Loopback(t.Context(), host); got != want {
			t.Errorf("Loopback(%q) = %v, want %v", host, got, want)
		}
	}
}
