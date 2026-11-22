package cache

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"
	"sync/atomic"
	"time"
)

// ErrCorrupt reports an entry whose bytes do not match the checksum stored with them.
var ErrCorrupt = errors.New("cache entry failed its checksum")

// Verified frames every value with its SHA-256, so a store that may return other bytes than were put (a remote, a
// shared disk) yields ErrCorrupt instead of a wrong entry.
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
	if got := sha256.Sum256(body); !bytes.Equal(got[:], sum) {
		return nil, false, ErrCorrupt
	}
	return body, true, nil
}

// Put stores the checksum of b followed by b.
func (v Verified) Put(k Key, b []byte) error {
	sum := sha256.Sum256(b)
	return v.Store.Put(k, append(sum[:], b...))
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
		if err := h.Signer.Sign(req, body, h.Clock()); err != nil {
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
type S3 struct {
	AccessKey, SecretKey, Region string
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
	canonical := strings.Join([]string{r.Method, r.URL.EscapedPath(), r.URL.RawQuery,
		"host:" + r.URL.Host, "x-amz-content-sha256:" + ph, "x-amz-date:" + stamp, "", headers, ph}, "\n")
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

// Tolerant passes calls to Store until the first error, then answers every Get with a miss and drops every Put, so an
// unreachable remote costs one failure per run, never the run itself; Err returns that first error.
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
