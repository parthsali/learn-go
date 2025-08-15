package main

import "fmt"

// enum -> enumerated types
// we dont have inbuild enums in go, we implement this using const

// Implementation of the enum (int)
// type OrderStatus int

// const (
// 	Received OrderStatus = iota
// 	confirmed
// 	Prepared
// 	Delivered
// )

type OrderStatus string

const (
	Received  OrderStatus = "received"
	Confirmed OrderStatus = "confirmed"
	Prepared  OrderStatus = "prepared"
	Delivered OrderStatus = "delivered"
)

func changeOrderStatus(status OrderStatus) {
	fmt.Println("Changing order status to :", status)
}

func main() {
	changeOrderStatus(Confirmed)
}
