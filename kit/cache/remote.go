package cache

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"path"
	"strings"
	"sync/atomic"
	"time"
)

// ErrCorrupt reports an entry whose bytes do not match the checksum stored with them.
var ErrCorrupt = errors.New("cache entry failed its checksum")

// Verified frames every value with the SHA-256 of its key and bytes, so a store that may return other bytes than were
// put, or the bytes of another key (a remote, a shared disk), yields ErrCorrupt instead of a wrong entry.
type Verified struct {
	Store
}

// Get returns the entry under k after checking its checksum.
func (v Verified) Get(k Key) ([]byte, bool, error) {
	raw, ok, err := v.Store.Get(k)
	if !ok || err != nil {
		return nil, ok, err
	}
	if len(raw) < sha256.Size {
		return nil, false, ErrCorrupt
	}
	sum, body := raw[:sha256.Size], raw[sha256.Size:]
	if got := frameSum(k, body); !bytes.Equal(got[:], sum) {
		return nil, false, ErrCorrupt
	}
	return body, true, nil
}

// Put stores the checksum of k and b followed by b.
func (v Verified) Put(k Key, b []byte) error {
	sum := frameSum(k, b)
	return v.Store.Put(k, append(sum[:], b...))
}

func frameSum(k Key, b []byte) [sha256.Size]byte {
	h := sha256.New()
	h.Write(k[:])
	h.Write(b)
	return [sha256.Size]byte(h.Sum(nil))
}

// Signer adds authentication to a request of an HTTP store, such as an S3 signature.
type Signer interface {
	Sign(r *http.Request, body []byte, now time.Time) error
}

// HTTP is a Store over HTTP: GET and PUT of Base followed by the key in hexadecimal; 404 is a miss. Context gives
// each request its context, and Clock the time a Signer stamps on it.
type HTTP struct {
	Base    string
	Client  *http.Client
	Signer  Signer
	Clock   func() time.Time
	Context func() context.Context
}

func (h HTTP) do(method string, k Key, body []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(h.Context(), method, strings.TrimSuffix(h.Base, "/")+"/"+k.String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if h.Signer != nil {
		var now time.Time
		if h.Clock != nil {
			now = h.Clock()
		}
		if err := h.Signer.Sign(req, body, now); err != nil {
			return nil, err
		}
	}
	client := h.Client
	if client == nil {
		client = http.DefaultClient
	}
	return client.Do(req)
}

// Get fetches the entry under k.
func (h HTTP) Get(k Key) ([]byte, bool, error) {
	resp, err := h.do(http.MethodGet, k, nil)
	if err != nil {
		return nil, false, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		b, err := io.ReadAll(resp.Body)
		return b, err == nil, err
	case http.StatusNotFound:
		return nil, false, nil
	}
	return nil, false, fmt.Errorf("GET %s: %s", k, resp.Status)
}

// Put uploads v under k.
func (h HTTP) Put(k Key, v []byte) error {
	resp, err := h.do(http.MethodPut, k, v)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("PUT %s: %s", k, resp.Status)
	}
	return nil
}

// S3 signs requests with AWS Signature Version 4, for S3 and compatible stores addressed by path (Base names the bucket).
// SessionToken, when set, is sent and signed as x-amz-security-token, as temporary credentials (OIDC, STS) require.
type S3 struct {
	AccessKey, SecretKey, Region, SessionToken string
}

// Sign sets the date, payload hash and authorization headers of r.
func (s S3) Sign(r *http.Request, body []byte, now time.Time) error {
	t := now.UTC()
	date, stamp := t.Format("20060102"), t.Format("20060102T150405Z")
	payload := sha256.Sum256(body)
	ph := hex.EncodeToString(payload[:])
	r.Header.Set("x-amz-date", stamp)
	r.Header.Set("x-amz-content-sha256", ph)
	headers := "host;x-amz-content-sha256;x-amz-date"
	lines := []string{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, "host:" + r.URL.Host, "x-amz-content-sha256:" + ph, "x-amz-date:" + stamp}
	if s.SessionToken != "" {
		r.Header.Set("x-amz-security-token", s.SessionToken)
		headers += ";x-amz-security-token"
		lines = append(lines, "x-amz-security-token:"+s.SessionToken)
	}
	canonical := strings.Join(append(lines, "", headers, ph), "\n")
	scope := date + "/" + s.Region + "/s3/aws4_request"
	ch := sha256.Sum256([]byte(canonical))
	toSign := "AWS4-HMAC-SHA256\n" + stamp + "\n" + scope + "\n" + hex.EncodeToString(ch[:])
	key := []byte("AWS4" + s.SecretKey)
	for _, part := range []string{date, s.Region, "s3", "aws4_request"} {
		key = mac(key, part)
	}
	r.Header.Set("Authorization", fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		s.AccessKey, scope, headers, hex.EncodeToString(mac(key, toSign))))
	return nil
}

func mac(key []byte, data string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(data))
	return h.Sum(nil)
}

// Bearer signs a request with a shared token in its Authorization header, for a server behind Authorized.
type Bearer struct {
	Token string
}

// Sign sets the Authorization header of r.
func (b Bearer) Sign(r *http.Request, _ []byte, _ time.Time) error {
	r.Header.Set("Authorization", "Bearer "+b.Token)
	return nil
}

// Authorized serves h only to requests whose Authorization header carries the bearer token, the scheme in any case
// (RFC 7235); every other request gets 401. The comparison takes the same time whatever the header holds.
func Authorized(token string, h http.Handler) http.Handler {
	want := sha256.Sum256([]byte(token))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		scheme, given, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		got := sha256.Sum256([]byte(strings.TrimLeft(given, " ")))
		if subtle.ConstantTimeCompare(got[:], want[:]) != 1 || !strings.EqualFold(scheme, "bearer") {
			w.Header().Set("WWW-Authenticate", `Bearer realm="vxc cache"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// Loopback reports whether host, an IP address or a name, reaches this machine only: a literal loopback address, or a
// name whose every resolved address is one.
func Loopback(ctx context.Context, host string) bool {
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback()
	}
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil || len(addrs) == 0 {
		return false
	}
	for _, a := range addrs {
		if !a.IP.IsLoopback() {
			return false
		}
	}
	return true
}

// ReadOnly reads Store and drops every Put, for a client that must not write a shared store.
type ReadOnly struct {
	Store
}

// Put does nothing.
func (ReadOnly) Put(Key, []byte) error { return nil }

// Handler serves a Store over HTTP with the protocol HTTP speaks, for a team cache on one host.
func Handler(s Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := hex.DecodeString(path.Base(r.URL.Path))
		if err != nil || len(raw) != len(Key{}) {
			http.Error(w, "bad key", http.StatusBadRequest)
			return
		}
		var k Key
		copy(k[:], raw)
		switch r.Method {
		case http.MethodGet:
			v, ok, err := s.Get(k)
			switch {
			case err != nil:
				http.Error(w, err.Error(), http.StatusInternalServerError)
			case !ok:
				http.NotFound(w, r)
			default:
				_, _ = w.Write(v)
			}
		case http.MethodPut:
			b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 256<<20))
			if err == nil {
				err = s.Put(k, b)
			}
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		default:
			http.Error(w, "GET or PUT", http.StatusMethodNotAllowed)
		}
	})
}

// Tolerant stops using Store after its first error, so an unreachable remote costs one failure per run; Err returns it.
// An entry that fails its checksum is a miss for its key only.
type Tolerant struct {
	Store Store
	err   *atomic.Pointer[error]
}

// NewTolerant wraps s.
func NewTolerant(s Store) Tolerant { return Tolerant{Store: s, err: new(atomic.Pointer[error])} }

func (t Tolerant) fail(err error) {
	if err != nil {
		t.err.CompareAndSwap(nil, &err)
	}
}

// Get returns the entry under k, or a miss once the store has failed.
func (t Tolerant) Get(k Key) ([]byte, bool, error) {
	if t.err.Load() != nil {
		return nil, false, nil
	}
	v, ok, err := t.Store.Get(k)
	if errors.Is(err, ErrCorrupt) {
		return nil, false, nil
	}
	t.fail(err)
	return v, ok && err == nil, nil
}

// Put stores v under k, or does nothing once the store has failed.
func (t Tolerant) Put(k Key, v []byte) error {
	if t.err.Load() == nil {
		t.fail(t.Store.Put(k, v))
	}
	return nil
}

// Err returns the first error of the store, or nil.
func (t Tolerant) Err() error {
	if e := t.err.Load(); e != nil {
		return *e
	}
	return nil
}
