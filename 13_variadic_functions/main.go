package main

// for any type : interface {} instead of int
func sum(nums ...int) int {
	total := 0
	for _, num := range nums {
		total += num
	}
	return total
}

// variadic function -> like printlin from fmt (we can n number of params)
func main() {
	// fmt.Println(1, 2, 3, 4, "hello")

	// nums := []int{1, 2, 3, 4, 5}
	// result1 := sum(nums...)
	// result2 := sum(1, 2, 4, 5, 6)
	// fmt.Println(result1, result2)
}
