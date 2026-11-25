package migrate

import (
	"github.com/versatile-sh/vxc/lint/rules/declgroups"
)

var grouperKeys = []struct {
	key string
	set func(*declgroups.Options) *bool
}{
	{"import-require-single-import", func(o *declgroups.Options) *bool { return &o.ImportSingle }},
	{"import-require-grouping", func(o *declgroups.Options) *bool { return &o.ImportGrouping }},
	{"const-require-single-const", func(o *declgroups.Options) *bool { return &o.ConstSingle }},
	{"const-require-grouping", func(o *declgroups.Options) *bool { return &o.ConstGrouping }},
	{"type-require-single-type", func(o *declgroups.Options) *bool { return &o.TypeSingle }},
	{"type-require-grouping", func(o *declgroups.Options) *bool { return &o.TypeGrouping }},
	{"var-require-single-var", func(o *declgroups.Options) *bool { return &o.VarSingle }},
	{"var-require-grouping", func(o *declgroups.Options) *bool { return &o.VarGrouping }},
}

func (p *plan) grouper(d *doc, s map[string]any, use func(string, string, Status, string)) {
	var o declgroups.Options
	for _, k := range grouperKeys {
		v, err := looseBool(s[k.key])
		if err != nil {
			d.failf(k.key, "cannot parse 'linters.settings.grouper.%s' as bool: %v", k.key, err)
			return
		}
		*k.set(&o) = v
	}
	p.declGroups = &o
	use("grouper", "decl-groups", Migrated, "")
}
