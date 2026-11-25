package template

type Template struct{}

func New(string) *Template { return &Template{} }

func (t *Template) Parse(string) (*Template, error) { return t, nil }
