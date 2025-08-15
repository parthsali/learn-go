package main

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/parthsali/go-pract/user"

	"github.com/parthsali/go-pract/auth"
)

func main() {
	auth.LoginWithCredentials("parthsali", "123456")
	session := auth.GetSession()

	fmt.Println("Session:", session)

	user := user.User{
		Id:    "1",
		Email: "parthsali04@gmail.com",
		Name:  "Parth",
	}

	fmt.Println("User:", user)

	color.Green(user.Name)
}
