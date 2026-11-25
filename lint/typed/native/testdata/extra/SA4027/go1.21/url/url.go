// Package url has the names of net/url under another path.
package url

type Values map[string][]string

func (Values) Add(k, v string) {}

type URL struct{}

func (*URL) Query() Values { return nil }
