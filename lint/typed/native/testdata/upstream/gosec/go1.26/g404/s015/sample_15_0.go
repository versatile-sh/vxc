package main

import "math/rand"

func main() {
	nums := []int{1, 2, 3}
	rand.Shuffle(len(nums), func(i, j int) {
		nums[i], nums[j] = nums[j], nums[i]
	})
}
