package main

import "fmt"

// const age = 21

func main() {
	// const name string = "golange"

	// constants can be reassigned
	// fmt.Println(age)

	// constant grouping

	const (
		port = 5000
		host = "localhost"
	)

	// this will cause an error
	// port = 8080

	fmt.Println(port, host)

}
