package main

import "math/rand"

func main() {
	p := rand.Perm(10) // bad
	println(len(p))
	f := rand.ExpFloat64() // bad
	println(f)
	nums := []int{1, 2, 3}
	rand.Shuffle(len(nums), func(i, j int) { // not security-sensitive
		nums[i], nums[j] = nums[j], nums[i]
	})
	println(nums[0])
}
