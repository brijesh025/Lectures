// entry point for the application is main package
package main

import (
	"fmt"
	"github.com/brijesh025/podcast/user"

	"github.com/brijesh025/podcast/auth" // import the auth package
	"github.com/fatih/color"
)

func main() {
	auth.LoginWithCredentials("brijesh@gmail.com", "secret123")
	fmt.Println("Login successful!")
	sessionToken := auth.GetSessionToken() // calling the function from auth package
	fmt.Println("Session Token:", sessionToken)

	newUser := user.User{
		Email: "brijesh@gmail.com",
		Name:  "Brijesh Singh",
	}
	// fmt.Println("New User:", newUser)
	color.Red("New User: %+v", newUser)
}
