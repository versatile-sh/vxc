package nolint

type Shape interface{ Area() float64 }

type square struct{ side float64 }

func (s square) Area() float64 { return s.side * s.side }

//nolint:ireturn // callers depend on the Shape contract only
func NewSquare(side float64) Shape { return square{side: side} } // want `NewSquare returns interface`

func NewOther(side float64) Shape { return square{side: side} } // want `NewOther returns interface`
