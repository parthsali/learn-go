package main

// normal function
// func add(a int, b int) int {
// 	return a + b
// }

// we can mention type only one time at end
// func add(a, b int) int {
// 	return a + b
// }

// we can return multiple values as well
// func getLanguages() (string, string, bool) {
// 	return "golang", "javascript", true
// }

// normally in golang we return two things
// first result from function
// second error (mostly)

// if we not using that value, then we can use _ for that.

// function can take another function as argunment
//	func processIt(fn func(a int) int) {
//		fn(1)
//	}

// function can return function
//
//	func processIt() func(a int) int {
//		return func(a int) int {
//			return a + 4
//		}
//	}
func main() {
	// c := add(5, 9)
	// fmt.Println(c)

	// if we not using that value, then we can use _ for that.
	// lang1, lang2, _ := getLanguages()
	// fmt.Println(lang1, lang2)

	// fn := func(a int) int {
	// 	return 2
	// }
	// processIt(fn)

	// fn := processIt()
	// fmt.Println(fn(5))
}
