package notime

type Time struct{}

func Now() Time { return Time{} }

func (Time) Sub(Time) int { return 0 }

func none(t Time) int { return Now().Sub(t) }
