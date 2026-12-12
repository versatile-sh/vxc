package app_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"sync"
	"testing"
)

type s3Fake struct {
	srv       *httptest.Server
	secret    string
	mu        sync.Mutex
	objects   map[string][]byte
	rejected  int
	accepted  int
	signedGet int
}

func hmacSum(key []byte, data string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(data))
	return h.Sum(nil)
}

func newS3Fake(t *testing.T, access, secret, region, bucket string) *s3Fake {
	t.Helper()
	f := &s3Fake{secret: secret, objects: map[string][]byte{}}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if !f.authentic(r, body, access, region) {
			f.mu.Lock()
			f.rejected++
			f.mu.Unlock()
			http.Error(w, "SignatureDoesNotMatch", http.StatusForbidden)
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/"+bucket+"/") {
			http.Error(w, "NoSuchBucket", http.StatusNotFound)
			return
		}
		f.mu.Lock()
		defer f.mu.Unlock()
		f.accepted++
		switch r.Method {
		case http.MethodPut:
			f.objects[r.URL.Path] = body
		case http.MethodGet:
			v, ok := f.objects[r.URL.Path]
			if !ok {
				http.Error(w, "NoSuchKey", http.StatusNotFound)
				return
			}
			f.signedGet++
			_, _ = w.Write(v)
		default:
			http.Error(w, "method", http.StatusMethodNotAllowed)
		}
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *s3Fake) authentic(r *http.Request, body []byte, access, region string) bool {
	auth, ok := strings.CutPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 ")
	if !ok {
		return false
	}
	fields := map[string]string{}
	for part := range strings.SplitSeq(auth, ",") {
		k, v, _ := strings.Cut(strings.TrimSpace(part), "=")
		fields[k] = v
	}
	cred := strings.Split(fields["Credential"], "/")
	if len(cred) != 5 || cred[0] != access || cred[2] != region || cred[3] != "s3" || cred[4] != "aws4_request" {
		return false
	}
	stamp := r.Header.Get("x-amz-date")
	if !strings.HasPrefix(stamp, cred[1]) {
		return false
	}
	sum := sha256.Sum256(body)
	if r.Header.Get("x-amz-content-sha256") != hex.EncodeToString(sum[:]) {
		return false
	}
	signed := strings.Split(fields["SignedHeaders"], ";")
	var canon []string
	canon = append(canon, r.Method, r.URL.EscapedPath(), r.URL.RawQuery)
	for _, h := range signed {
		v := r.Header.Get(h)
		if h == "host" {
			v = r.Host
		}
		canon = append(canon, h+":"+strings.TrimSpace(v))
	}
	canon = append(canon, "", fields["SignedHeaders"], r.Header.Get("x-amz-content-sha256"))
	ch := sha256.Sum256([]byte(strings.Join(canon, "\n")))
	scope := strings.Join(cred[1:], "/")
	toSign := "AWS4-HMAC-SHA256\n" + stamp + "\n" + scope + "\n" + hex.EncodeToString(ch[:])
	key := []byte("AWS4" + f.secret)
	for _, part := range cred[1:] {
		key = hmacSum(key, part)
	}
	return hmac.Equal([]byte(hex.EncodeToString(hmacSum(key, toSign))), []byte(fields["Signature"]))
}

func (f *s3Fake) stored() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.objects)
}

func setS3Env(t *testing.T, endpoint, secret string) {
	t.Helper()
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIDEXAMPLE")
	t.Setenv("AWS_SECRET_ACCESS_KEY", secret)
	t.Setenv("AWS_REGION", "eu-west-1")
	t.Setenv("AWS_ENDPOINT_URL", endpoint)
	t.Setenv("AWS_SESSION_TOKEN", "")
}

func TestS3RemoteCacheReplaysOnASecondCleanMachineThroughSignedRequests(t *testing.T) {
	env(t)
	fake := newS3Fake(t, "AKIDEXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", "eu-west-1", "ci-bucket")
	setS3Env(t, fake.srv.URL, "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY")
	first, second := newMachine(t), newMachine(t)
	wantCode, want := goTestOracle(t, first.dir, "-count=1", "-v", "./...")
	remote := "s3://ci-bucket/" + path.Join("team", "vx")

	code1, out1, err1 := first.run(t, remote, remoteArgs...)
	mustSameOutcome(t, "s3 run 1 vs go test", wantCode, want, code1, out1, err1)
	if fake.stored() < 20 {
		t.Fatalf("the bucket holds %d objects after run 1; stderr %q", fake.stored(), err1)
	}
	code2, out2, err2 := second.run(t, remote, remoteArgs...)
	mustSameOutcome(t, "s3 run 2 (empty local cache) vs go test", wantCode, want, code2, out2, err2)
	mustSameOutcome(t, "s3 run 2 vs run 1", code1, out1, code2, out2, err2)
	if !strings.Contains(out2, "ok  \texample.com/rc/a\t(cached)") || !strings.Contains(out2, "ok  \texample.com/rc/b\t(cached)") {
		t.Fatalf("passing packages must replay from the bucket: %q", out2)
	}
	fake.mu.Lock()
	defer fake.mu.Unlock()
	if fake.rejected != 0 || fake.signedGet == 0 {
		t.Fatalf("rejected %d signatures, %d signed reads served", fake.rejected, fake.signedGet)
	}
}

func TestS3RemoteCacheWithTheWrongSecretIsRejectedAndTheRunStillPasses(t *testing.T) {
	env(t)
	fake := newS3Fake(t, "AKIDEXAMPLE", "the-real-secret", "eu-west-1", "ci-bucket")
	setS3Env(t, fake.srv.URL, "a-wrong-secret")
	m := newMachine(t)
	wantCode, want := goTestOracle(t, m.dir, "-count=1", "-v", "./...")
	code, out, errOut := m.run(t, "s3://ci-bucket/team", remoteArgs...)
	mustSameOutcome(t, "run with a wrong secret vs go test", wantCode, want, code, out, errOut)
	fake.mu.Lock()
	defer fake.mu.Unlock()
	if len(fake.objects) != 0 || fake.rejected == 0 {
		t.Fatalf("objects %d rejected %d: a request with a bad signature must be refused and stop the remote", len(fake.objects), fake.rejected)
	}
}
