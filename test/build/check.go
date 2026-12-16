package build

import "context"

// Check compiles and vets the package of r, which has no test files, with the scheduled batch of r, as go test does.
// Only a nil error is a verdict; the caller leaves a package with any error to go.
func Check(ctx context.Context, r Request) error {
	b, p := r.Batch, r.Package
	if b == nil || b.sched == nil {
		return unsupported("no scheduled batch holds %s", p.ImportPath)
	}
	if b.sched.export(p.ImportPath) == "" {
		return unsupported("%s did not build", p.ImportPath)
	}
	return b.vetTests(ctx, p, r.Instrument, importcfg{}, r.Env)
}
