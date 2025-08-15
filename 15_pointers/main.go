package main

import "fmt"

// pointers are used to store address of the variable

// by value (copy is created in this function so when we modify this, original variable's value wont be changed)
// func changeNum(num int) {
// 	num = 5
// 	fmt.Println("In changeNum", num)
// }

// reference of the variable (address)
func changeNum2(num *int) {
	*num = 5
	fmt.Println("In changeNum2", *num)
}

func main() {
	num := 1

	// calling change num function
	// changeNum(num)

	// prints the address of the num
	// fmt.Println("Address of num", &num)
	// fmt.Println("In main", num)

	changeNum2(&num)
	fmt.Println("Num in main", num)
}
