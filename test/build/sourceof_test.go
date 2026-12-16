package build

import "context"

// SourceOfTest is the graph and the go env answers, GOCACHE among them, that vxtest hands to a scheduled build.
func SourceOfTest(ctx context.Context, dir string, env []string, in Instrument, pkgs []Package) (*Source, error) {
	keys := append(ToolEnv(), "GOCACHE")
	vals, err := goEnv(ctx, dir, env, keys...)
	if err != nil {
		return nil, err
	}
	flags, err := in.listFlags(vals["GOOS"], vals["GOARCH"], dir)
	if err != nil {
		return nil, err
	}
	tested := make([]string, len(pkgs))
	for i, p := range pkgs {
		tested[i] = p.ImportPath
	}
	g, err := LoadGraph(ctx, dir, env, flags, tested)
	return &Source{Graph: g, Env: vals}, err
}
