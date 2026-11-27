package db

type Rows struct{}

func (*Rows) Next() bool   { return false }
func (*Rows) Err() error   { return nil }
func (*Rows) Close() error { return nil }

func Query() (*Rows, error) { return &Rows{}, nil }
