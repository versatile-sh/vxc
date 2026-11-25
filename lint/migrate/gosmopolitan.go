package migrate

import "github.com/versatile-sh/vxc/lint/typedapi"

func (p *plan) gosmopolitan(d *doc, s map[string]any) {
	settings, err := typedapi.DecodeGosmopolitan(s)
	if err != nil {
		d.failf("gosmopolitan", "%s", err)
		return
	}
	opts := settings.Map()
	if len(opts) == 0 {
		return
	}
	if p.typedOpts == nil {
		p.typedOpts = map[string]map[string]any{}
	}
	p.typedOpts["gosmopolitan"] = opts
}
