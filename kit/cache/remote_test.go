package cache_test

import (
	"crypto/sha256"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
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
