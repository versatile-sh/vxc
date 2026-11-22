// Package probe measures where a typed linter spends its time: package listing, type checking and in-memory rechecks.
package probe

import (
	"fmt"
	"time"

	"golang.org/x/tools/go/packages"

	"github.com/versatile-sh/go-versatile-lint/port"
)

// Phase names one packages.Load mode measured by Load.
type Phase string

const (
	// List resolves package names, files and imports only, what go list does.
	List Phase = "list"
	// TypesRoots type-checks the root packages from source and their dependencies from export data.
	TypesRoots Phase = "typesroot"
	// TypesAll type-checks every package, dependencies included, from source.
	TypesAll Phase = "types"
)

// Loaded is the outcome of one Load: how many root and total packages and how long it took.
type Loaded struct {
	Phase    Phase
	Roots    int
	Packages int
	Elapsed  time.Duration
}

// Load runs packages.Load for one phase in dir, timed with now, and counts what it returned.
func Load(now port.Clock, dir, pattern string, phase Phase) (Loaded, error) {
	mode, err := modeOf(phase)
	if err != nil {
		return Loaded{}, err
	}
	start := now()
	pkgs, err := packages.Load(&packages.Config{Mode: mode, Dir: dir}, pattern)
	if err != nil {
		return Loaded{}, err
	}
	n := 0
	packages.Visit(pkgs, nil, func(*packages.Package) { n++ })
	return Loaded{Phase: phase, Roots: len(pkgs), Packages: n, Elapsed: now().Sub(start)}, nil
}

func modeOf(p Phase) (packages.LoadMode, error) {
	base := packages.NeedName | packages.NeedFiles
	switch p {
	case List:
		return base | packages.NeedImports, nil
	case TypesRoots:
		return base | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo, nil
	case TypesAll:
		return base | packages.NeedImports | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedDeps, nil
	}
	return 0, fmt.Errorf("unknown phase %q", p)
}
