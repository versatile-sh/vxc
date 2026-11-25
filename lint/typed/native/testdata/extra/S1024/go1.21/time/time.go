package time

type Time struct{}

func (Time) Sub(Time) int { return 0 }

func Now() Time { return Time{} }
