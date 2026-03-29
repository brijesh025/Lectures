package auth

import "fmt"

func LoginWithCredentials /*to make this public to other folder and packages we need to capitalize the first letter*/(username, password string) {
	fmt.Printf("Logging in with username: %s and password: %s\n", username, password)
}