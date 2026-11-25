package twice

type T struct{}

func dup(a int) int { return 1 }

func (*T) m(a int) int { return 1 }

func use() { _ = dup(1) + dup(2) + new(T).m(3) }
