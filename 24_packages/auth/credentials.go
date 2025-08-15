package auth

import "fmt"

// starting with small letter then it will be for only that package
// if we want to use to outside the package then start with capital name -> function's name
func LoginWithCredentials(username string, password string) {
	fmt.Println("Login user using", username, password)
}
