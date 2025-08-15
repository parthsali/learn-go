package main

import (
	"fmt"
	"time"
)

// struct -> user defined data type

type customer struct {
	name  string
	phone string
}

// order struct
type order struct {
	id        string
	amount    float32
	status    string
	createdAt time.Time // nanosecond precision
	customer
}

// constructor
// func newOrder(id string, amount float32, status string) *order {
// 	myOrder := order{
// 		id:        id,
// 		amount:    amount,
// 		status:    status,
// 		createdAt: time.Now(),
// 	}
// 	return &myOrder
// }

// update the status (helper function for the struct)
// func (o *order) changeStatus(status string) {
// 	// o.status = status -> this will also word :)
// 	(*o).status = status
// }

// if we are not modifying the value then no need to use * (ref)
// func (o order) getAmount() float32 {
// 	return o.amount
// }

func main() {
	// creating instance of struct
	// order1 := order{
	// 	id:     "1",
	// 	amount: 50,
	// 	status: "received",
	// }

	// adding created add after instance is created
	// order1.createdAt = time.Now()

	// any field can be accessed using . and also updated using .
	// fmt.Println(order1.status)

	// fmt.Println(order1)

	// order2 := order{
	// 	id:        "2",
	// 	amount:    100,
	// 	status:    "delivered",
	// 	createdAt: time.Now(),
	// }

	// order2.changeStatus("confirmed")
	// fmt.Println(order2.getAmount())

	// fmt.Println(order2)

	// order3 := newOrder("3", 150, "received")
	// fmt.Println(order3)

	// inline struct
	// language := struct {
	// 	name   string
	// 	isGood bool
	// }{"golang", true}

	// fmt.Println(language)

	// new customer and order
	newCustomer := customer{
		name:  "Parth",
		phone: "123456",
	}

	newOrder := order{
		id:     "4",
		amount: 200,
		status: "received",
		// customer: newCustomer,
		customer: customer{
			name:  "Adi",
			phone: "123456",
		},
	}

	fmt.Println(newCustomer)
	fmt.Println(newOrder)
}
