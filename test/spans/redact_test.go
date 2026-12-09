package spans

import (
	"strings"
	"testing"
)

func TestSummaryKeepsOnlyWhatIsKnownSafe(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"go test line", []string{"go", "test", "-race", "-count=1", "-p", "4", "-tags=x", "./pkg/...", "example.com/mod/p"}, "test -race -count=1 -p 4 -tags=x ./pkg/... example.com/mod/p"},
		{"test binary flags", []string{"p.test", "-test.run=^TestA?$", "-test.v=test2json", "-test.timeout=10m"}, "-test.run=^TestA?$ -test.v=test2json -test.timeout=10m"},
		{"git line", []string{"git", "-C", "/repo", "rev-parse", "--show-toplevel", "--git-dir"}, "-C /repo rev-parse --show-toplevel --git-dir"},
		{"go env names", []string{"go", "env", "-json", "GOFLAGS", "GOMODCACHE"}, "env -json GOFLAGS GOMODCACHE"},
		{"file path", []string{"go", "-o", "/tmp/x/p.test", "./a.go"}, "-o /tmp/x/p.test ./a.go"},

		{"git object under a diff", []string{"git", "diff", "0123456789abcdef0123456789abcdef01234567"}, "diff 0123456789abcdef0123456789abcdef01234567"},
		{"object name outside git", []string{"go", "0123456789abcdef0123456789abcdef01234567"}, "redacted"},
		{"object name under a git verb without objects", []string{"git", "status", "deadbeef"}, "status redacted"},
		{"token word after a go verb", []string{"go", "test", "ghp_secrettoken"}, "test redacted"},
		{"git ls-tree", []string{"git", "-c", "core.quotepath=off", "ls-tree", "-r", "-z", "--full-tree", "HEAD"}, "-c core.quotepath=off ls-tree -r -z --full-tree HEAD"},
		{"git config other than quotepath", []string{"git", "-c", "core.sshCommand=x"}, "-c redacted"},
		{"git show of a path", []string{"git", "show", "abc123:dir/file.go"}, "show abc123:dir/file.go"},
		{"git verify", []string{"git", "rev-parse", "--verify", "--quiet", "main^{commit}"}, "rev-parse --verify --quiet main^{commit}"},
		{"git merge-base", []string{"git", "merge-base", "origin/main", "HEAD"}, "merge-base origin/main HEAD"},
		{"git ls-files", []string{"git", "ls-files", "--others", "--exclude-standard", "-z"}, "ls-files --others --exclude-standard -z"},
		{"test2json", []string{"test2json", "-t", "-p", "example.com/p"}, "-t -p example.com/p"},
		{"test2json package with an at sign", []string{"test2json", "-p", "a@b"}, "-p redacted"},
		{"run pattern with unicode", []string{"go", "-run=T\u00ebst"}, "-run=redacted"},
		{"run pattern percent-encoded", []string{"go", "-run=a%40b"}, "-run=redacted"},
		{"tags allowed charset", []string{"go", "-tags=a,b_c.d"}, "-tags=a,b_c.d"},
		{"tags with a space", []string{"go", "-tags=a b"}, "-tags=redacted"},
		{"relative output path", []string{"go", "-o", "../out/p.test"}, "-o ../out/p.test"},
		{"output path percent-encoded", []string{"go", "-o=p%40.test"}, "-o=redacted"},
		{"output path with unicode", []string{"go", "-o=\u00e9/x"}, "-o=redacted"},
		{"directory flag with an at sign", []string{"go", "-C=ghp_x@h"}, "-C=redacted"},
		{"count that is not a number", []string{"go", "-count=abc"}, "-count=redacted"},
		{"compound duration", []string{"go", "-timeout=1h30m"}, "-timeout=1h30m"},
		{"shuffle seed", []string{"go", "-test.shuffle=on"}, "-test.shuffle=on"},
		{"shuffle with a word", []string{"go", "-test.shuffle=secret"}, "-test.shuffle=redacted"},
		{"ipv6 host with a port", []string{"go", "http://[::1]:8080/x?mail=a@b"}, "http://[::1]:8080/x?mail=redacted"},
		{"ipv6 host", []string{"go", "http://[::1]/p"}, "http://[::1]/p"},
		{"ipv6 host with userinfo", []string{"go", "http://u:secret@[::1]:80/x"}, "http://redacted@[::1]:80/x"},
		{"percent-encoded userinfo", []string{"go", "https://us%40er:p%3Aw@host/x"}, "https://redacted@host/x"},
		{"slash in the password", []string{"go", "https://user:pa/ss@host/x"}, "https://redacted@host/x"},
		{"percent-encoded token in the path", []string{"go", "https://host/%67hp_abcdefgh"}, "https://host/redacted"},
		{"broken percent escape in the path", []string{"go", "https://host/%zz"}, "https://host/redacted"},
		{"github token in the path", []string{"go", "https://host/api/ghp_abc"}, "https://host/api/redacted"},
		{"hex token in the path", []string{"go", "https://host/v1/0123456789abcdef0123/x"}, "https://host/v1/redacted/x"},
		{"slack token in the path", []string{"go", "https://host/xoxb-1"}, "https://host/redacted"},
		{"sk token in the path", []string{"go", "https://host/sk-abc"}, "https://host/redacted"},
		{"base64 segment in the path", []string{"go", "https://host/QWxhZGRpbjpvcGVuIHNlc2FtZQ"}, "https://host/redacted"},
		{"nineteen character segment", []string{"go", "https://host/abcdefghijklmnopqrs"}, "https://host/abcdefghijklmnopqrs"},
		{"twenty character segment", []string{"go", "https://host/abcdefghijklmnopqrst"}, "https://host/redacted"},
		{"unicode host and query", []string{"go", "https://h\u00f4st/x?q=\u00e9"}, "https://h\u00f4st/x?q=redacted"},
		{"token as a query key", []string{"go", "https://host/x?ghp_abcdefghijklmnopqrstu=1"}, "https://host/x?redacted"},
		{"remote flag with a plain value", []string{"go", "-remote=secret"}, "-remote=redacted"},
		{"scheme-less userinfo", []string{"go", "user:secret@host/path"}, "redacted"},
		{"double slash userinfo", []string{"go", "//user:secret@host"}, "redacted"},
		{"userinfo without password", []string{"go", "ghp_secret@host/path"}, "redacted"},
		{"env assignment", []string{"go", "KEY=secret"}, "KEY=redacted"},
		{"env assignment with url", []string{"go", "GOPROXY=https://u:secret@host"}, "GOPROXY=redacted"},
		{"long flag assignment", []string{"go", "--token=abc"}, "--token=redacted"},
		{"long flag separate value", []string{"go", "--token", "abc", "./p"}, "--token redacted ./p"},
		{"short flag header", []string{"curl", "-H", "Authorization: Bearer secret", "https://host/x"}, "-H redacted https://host/x"},
		{"header joined", []string{"curl", "-HAuthorization:Bearer secret"}, "redacted"},
		{"bare word", []string{"go", "secret"}, "redacted"},
		{"bare word with extension it does not own", []string{"go", "secret.value"}, "redacted"},
		{"ldflags joined", []string{"go", "-ldflags=-X main.token=secret"}, "-ldflags=redacted"},
		{"ldflags separate", []string{"go", "build", "-ldflags", "-X main.token=secret", "./..."}, "build -ldflags redacted ./..."},
		{"linker X", []string{"link", "-X", "main.token=secret", "-o", "out"}, "-X redacted -o out"},
		{"linker X joined", []string{"link", "-X=main.token=secret"}, "-X=redacted"},
		{"safe flag with an at sign", []string{"go", "-tags=a@b"}, "-tags=redacted"},
		{"safe flag with a url", []string{"go", "-o=https://u:secret@h"}, "-o=redacted"},
		{"boolean flag with a value", []string{"go", "-race=secret"}, "-race=redacted"},
		{"after double dash", []string{"go", "test", "--", "secret", "./p"}, "test -- redacted ./p"},
		{"empty flag name", []string{"go", "-=secret"}, "redacted"},
		{"flag name with space", []string{"go", "-a b=secret"}, "redacted"},
		{"url with userinfo", []string{"go", "https://user:secret@example.com/cache"}, "https://redacted@example.com/cache"},
		{"url that does not parse", []string{"go", "https://user:p%zzw@host/x"}, "https://redacted@host/x"},
		{"space in the password", []string{"go", "https://user:pa ss@host/x"}, "https://redacted@host/x"},
		{"hash in the password", []string{"go", "https://user:pa#ss@host/x"}, "https://redacted@host/x"},
		{"question mark in the password", []string{"go", "https://user:pa?ss@host/x"}, "https://redacted@host/x"},
		{"at sign in the password", []string{"go", "https://user:p@ss@host/x"}, "https://redacted@host/x"},
		{"at sign only in the query", []string{"go", "https://host/x?mail=a@b&token=SECRET"}, "https://host/x?mail=redacted&token=redacted"},
		{"at sign in the fragment", []string{"go", "https://host/x#a@b"}, "https://host/x#redacted"},
		{"port is not userinfo", []string{"go", "https://host:8080/x?mail=a@b"}, "https://host:8080/x?mail=redacted"},
		{"query values", []string{"go", "https://host/x?token=secret&a=b;c=d"}, "https://host/x?token=redacted&a=redacted&c=redacted"},
		{"query pair without a key", []string{"go", "https://host/x?SECRET"}, "https://host/x?redacted"},
		{"password and query", []string{"go", "https://u:secret@host/x?token=secret2#frag"}, "https://redacted@host/x?token=redacted#redacted"},
		{"remote flag url", []string{"go", "-remote=https://u:secret@host/x?k=secret"}, "-remote=https://redacted@host/x?k=redacted"},
		{"remote flag separate", []string{"go", "-remote", "https://u:secret@host"}, "-remote https://redacted@host"},
		{"unknown flag url", []string{"go", "-endpoint=https://u:secret@host"}, "-endpoint=redacted"},
		{"scheme with a space", []string{"go", "a b://host/secret"}, "redacted"},
		{"ssh url", []string{"git", "ssh://git:secret@host/repo.git"}, "ssh://redacted@host/repo.git"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := summary(c.args)
			if got != c.want {
				t.Fatalf("summary(%q) = %q, want %q", c.args, got, c.want)
			}
			if strings.Contains(strings.ToLower(got), "secret") {
				t.Fatalf("summary keeps a secret: %q", got)
			}
		})
	}
}
