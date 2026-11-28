package host_test

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

const gosecSecretPatternsSrc = `package secrets

const v1 = "AKIAZ7QX3MP9LKD2WRTB"                         // want ` + "`G101: Potential hardcoded credentials: AWS API Key`" + `
const v2 = "ghp_Zq7XmP3kL9dW2rTbN5vY8cH1jF6sA4gE0uQi"     // want ` + "`G101: Potential hardcoded credentials: GitHub personal access token`" + `
const v3 = "sk_live_9fQ2mX7pLk3ZrT8vB1nW4cYd"             // want ` + "`G101: Potential hardcoded credentials: Stripe API Key`" + `
const v4 = "ghs_Zq7XmP3kL9dW2rTbN5vY8cH1jF6sA4gE0uQi"     // want ` + "`G101: Potential hardcoded credentials: GitHub action temporary token`" + `
const v5 = "plain words that match no secret pattern at all"
`

func TestGosecSecretPatternsMatchOnConcurrentFirstUse(t *testing.T) {
	dir := t.TempDir()
	pkg := filepath.Join(dir, "src", "secrets")
	if err := os.MkdirAll(pkg, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "a.go"), []byte(gosecSecretPatternsSrc), 0o600); err != nil {
		t.Fatal(err)
	}
	l := gosecLinter(t)
	var wg sync.WaitGroup
	for range 4 {
		a, err := l.Configure(map[string]any{"includes": []any{"G101"}})
		if err != nil {
			t.Fatal(err)
		}
		wg.Go(func() { analysistest.Run(t, dir, a, "secrets") })
	}
	wg.Wait()
}
