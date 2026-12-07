package accept

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const fingerprintPrefix = "hmac-sha256:"

var (
	secretKey      = regexp.MustCompile(`(?i)(TOKEN|SECRET|PASSW|CREDENTIAL|APIKEY|API_KEY|PRIVATE_KEY)`)
	urlCredentials = regexp.MustCompile(`[A-Za-z][A-Za-z0-9+.-]*://([^/@\s,|]+)@`)
)

func loadSalt(cache string) ([]byte, error) {
	path := filepath.Join(cache, "salt")
	b, err := os.ReadFile(path)
	if err == nil && len(b) >= 32 {
		return b, nil
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	b = make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp(cache, "salt-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return nil, err
	}
	if err := tmp.Close(); err != nil {
		return nil, err
	}
	if err := os.Link(tmp.Name(), path); err != nil && !errors.Is(err, fs.ErrExist) {
		return nil, err
	}
	return os.ReadFile(path)
}

func (h *harness) mac(b []byte) string {
	m := hmac.New(sha256.New, h.salt)
	m.Write(b)
	return hex.EncodeToString(m.Sum(nil))
}

func (h *harness) fingerprint(v string) string {
	return fingerprintPrefix + h.mac([]byte(v))[:16]
}

func sensitive(k, v string) bool {
	return v != "" && (secretKey.MatchString(k) || urlCredentials.MatchString(v))
}

func (h *harness) showEnv(k, v string) string {
	if !sensitive(k, v) {
		return h.public(v)
	}
	fp := h.fingerprint(v)
	h.secretMu.Lock()
	defer h.secretMu.Unlock()
	if h.secrets == nil {
		h.secrets = map[string]string{}
	}
	forms := []string{v}
	for _, m := range urlCredentials.FindAllStringSubmatch(v, -1) {
		forms = append(forms, m[1])
		if _, pass, ok := strings.Cut(m[1], ":"); ok {
			forms = append(forms, pass)
		}
	}
	for _, f := range forms {
		if len(f) < 6 {
			continue
		}
		h.secrets[f] = fp
		if b, err := json.Marshal(f); err == nil {
			h.secrets[strings.Trim(string(b), `"`)] = fp
		}
	}
	return fp
}

func (h *harness) redact(s string) string {
	h.secretMu.Lock()
	defer h.secretMu.Unlock()
	keys := make([]string, 0, len(h.secrets))
	for k := range h.secrets {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b string) int { return len(b) - len(a) })
	for _, k := range keys {
		s = strings.ReplaceAll(s, k, h.secrets[k])
	}
	return urlCredentials.ReplaceAllStringFunc(s, func(m string) string {
		scheme, info, _ := strings.Cut(m, "://")
		if !strings.Contains(info, ":") {
			return m
		}
		return scheme + "://" + fingerprintPrefix + "userinfo@"
	})
}

func (h *harness) redactFile(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if r := h.redact(string(b)); r != string(b) {
		return os.WriteFile(path, []byte(r), 0o600)
	}
	return nil
}

type redactor struct {
	h *harness
	w io.Writer
}

func (r redactor) Write(p []byte) (int, error) {
	if _, err := io.WriteString(r.w, r.h.redact(string(p))); err != nil {
		return 0, err
	}
	return len(p), nil
}
