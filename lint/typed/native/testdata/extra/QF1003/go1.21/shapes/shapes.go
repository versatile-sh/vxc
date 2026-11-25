package shapes

type T struct{ x int }

func f() int { return 0 }

func chains(x, y int, t T, s string, p *T) {
	if x == 1 {
		println(1)
	} else if x == 2 {
		println(2)
	}
	if x == 1 {
		println(1)
	} else if x == 2 || x == 3 {
		println(2)
	} else if x == (4) {
		println(4)
	} else {
		println(0)
	}
	if x == 1 {
		println(1)
	}
	if x == 1 {
		println(1)
	} else {
		println(0)
	}
	if x == 1 {
		println(1)
	} else if y == 2 {
		println(2)
	}
	if x == 1 || y == 2 {
		println(1)
	} else if x == 3 {
		println(3)
	}
	if (x) == 1 {
		println(1)
	} else if x == 2 {
		println(2)
	}
	if (x == 1) || (x == 2) {
		println(1)
	} else if x == 3 {
		println(3)
	}
	if t.x == 1 {
		println(1)
	} else if t.x == 2 {
		println(2)
	}
	if p.x == 1 {
		println(1)
	} else if (*p).x == 2 {
		println(2)
	}
	if s == "a" {
		println(1)
	} else if s == "b" {
		println(2)
	}
	if f() == 1 {
		println(1)
	} else if f() == 2 {
		println(2)
	}
	if x == f() {
		println(1)
	} else if x == 2 {
		println(2)
	}
	if x == 1 && y == 1 {
		println(1)
	} else if x == 2 {
		println(2)
	}
	if x != 1 {
		println(1)
	} else if x == 2 {
		println(2)
	}
	if v := x; v == 1 {
		println(1)
	} else if v == 2 {
		println(2)
	}
	if x == 1 {
		println(1)
	} else if v := x; v == 2 {
		println(2)
	}
	if 1 == x {
		println(1)
	} else if 2 == x {
		println(2)
	}
	if x == 1 {
		if y == 1 {
			println(1)
		} else if y == 2 {
			println(2)
		}
	} else if x == 2 {
		println(2)
	}
	if x == 1 {
		println(1)
	} else {
		if x == 2 {
			println(2)
		} else if x == 3 {
			println(3)
		}
	}
}

func branches(x int) {
	for {
		if x == 1 {
			break
		} else if x == 2 {
			println(2)
		}
		if x == 1 {
			println(1)
		} else if x == 2 {
			continue
		}
		if x == 1 {
			goto end
		} else if x == 2 {
			println(2)
		}
		if x == 1 {
			for {
				break
			}
		} else if x == 2 {
			println(2)
		}
		if x == 1 {
			func() {
				for {
					break
				}
			}()
		} else if x == 2 {
			println(2)
		}
	}
end:
	if x == 1 {
		println(1)
	} else if x == 2 {
		println(2)
	} else if x == 3 {
		println(3)
	} else if x == 4 {
		println(4)
	}
}

func generic[T comparable](x, a, b T) {
	if x == a {
		println(1)
	} else if x == b {
		println(2)
	}
}

func values(x any, ch chan int, arr [2]int) {
	if x == nil {
		println(1)
	} else if x == 1 {
		println(2)
	}
	if arr == [2]int{} {
		println(1)
	} else if arr == ([2]int{1, 2}) {
		println(2)
	}
	if x == (<-ch) {
		println(1)
	} else if x == 2 {
		println(2)
	}
	if -arr[0] == 1 {
		println(1)
	} else if -arr[0] == 2 {
		println(2)
	}
	if arr[0] == 1 {
		println(1)
	} else if arr[1] == 2 {
		println(2)
	}
}
