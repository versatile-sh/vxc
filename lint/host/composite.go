package host

import "golang.org/x/tools/go/analysis"

func runSubs(pass *analysis.Pass, subs []*analysis.Analyzer) error {
	for _, sub := range subs {
		p := *pass
		p.Analyzer = sub
		p.Report = func(d analysis.Diagnostic) {
			d.Message = sub.Name + ": " + d.Message
			pass.Report(d)
		}
		if _, err := sub.Run(&p); err != nil {
			return err
		}
	}
	return nil
}
