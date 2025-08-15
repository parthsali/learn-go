package main

import "fmt"

// slice -> dynamic array
// most used construct in go
// + useful methods
func main() {
	// uninitialized slice, is nil (NULL)
	// var nums []int
	// fmt.Println(nums == nil) -> true

	// fmt.Println(len(nums)) -> 0

	// make (type, initial size, initial capacity)
	// we can increase size if we want
	// var nums = make([]int, 2)
	// fmt.Println(nums) -> [0 0]
	// fmt.Println(nums == nil) -> false

	// capacity : maximum number of elements can fit
	var nums = make([]int, 0, 5)
	// fmt.Println(cap(nums))

	nums = append(nums, 1)
	nums = append(nums, 2)
	nums = append(nums, 3)
	nums = append(nums, 4)
	fmt.Println(cap(nums))
	fmt.Println(len(nums))
	fmt.Println(nums)

}
