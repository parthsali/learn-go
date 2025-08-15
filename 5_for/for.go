package main

import "fmt"

// for -> only construct in go for looping
func main() {
	// while loop

	// i := 1
	// for i <= 5 {
	// 	fmt.Println(i)
	// 	i = i + 1
	// }

	// infinite loop

	// for {
	// 	println(1)
	// }

	//classic for loop
	// for i := 0; i < 5; i++ {
	// 	if i == 2 {
	// 		continue
	// 	}
	// 	fmt.Println(i)
	// }

	// range
	// print from 0 to 2
	for i := range 3 {
		fmt.Println(i)
	}
}
