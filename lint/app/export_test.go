package app

import "github.com/versatile-sh/vxc/kit/port"

// PeerTypecheck is the peer typecheck of a typed run that needs export data, narrowed when hinted and the hints allow it.
func PeerTypecheck(patterns []string, found []port.Finding, broken []string, hinted bool) ([]port.Finding, []string, error) {
	return peer{root: ".", modRoot: ".", typed: true, found: found, hinted: hinted}.typecheck("", patterns, true, broken)
}

// WholeTypecheck is the same typecheck from one export listing of every pattern, never narrowed.
func WholeTypecheck(patterns []string, found []port.Finding) ([]port.Finding, []string, error) {
	p := peer{root: ".", modRoot: ".", typed: true, found: found}
	out, dir, err := p.list(patterns, true)
	if err != nil {
		return nil, nil, err
	}
	issues, logged, _, err := p.judge(out, dir, true)
	return issues, logged, err
}
