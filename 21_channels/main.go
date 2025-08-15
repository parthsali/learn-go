package main

import "fmt"

// func processNum(numChan chan int) {
// 	for num := range numChan {
// 		fmt.Println("Processing number :", num)
// 		time.Sleep(time.Second * 1)
// 	}
// }

// func sum(result chan int, num1 int, num2 int) {
// 	numSum := num1 + num2
// 	result <- numSum
// }

func task(done chan bool) {
	defer func() { done <- true }()
	fmt.Println("Processing task...")
}

// channels are use for communication between go routines
func main() {
	// messageChan := make(chan string)

	// send data in the channel
	// messageChan <- "ping" // blocking

	// receive the data from the channel
	// storing message "ping" into msg variable
	// msg := <-messageChan

	// fmt.Println(msg)

	// numChan := make(chan int)

	// go processNum(numChan)

	// numChan <- 10
	// for {
	// 	numChan <- rand.IntN(100)
	// }

	// result := make(chan int)

	// go sum(result, 50, 30)

	// res := <-result

	// fmt.Println(res)

	done := make(chan bool)
	go task(done)

	<-done // blocked
}
