package split

import "fmt"

func hit(n int) {
	hits.Add(int64(len(fmt.Sprint(n))))
	hits.Add(int64(n + 1))
}
