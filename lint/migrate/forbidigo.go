package migrate

func (d *doc) forbidigoV2(s map[string]any) {
	for i, e := range d.list(s, "forbid") {
		if _, ok := e.(string); ok {
			d.failf("forbid", "'linters.settings.forbidigo.forbid[%d]' expected a map, got '%T'", i, e)
			return
		}
	}
}
