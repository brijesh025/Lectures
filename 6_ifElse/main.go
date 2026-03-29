package main
import "fmt"

func main(){
	age := 10
	if age>=18 {
		fmt.Println("You are an adult")
	} else { //else must be in same line here, otherwise it will cause error
		fmt.Println("You are a child")
	}
	// we cam also declare variable in if statement, but it will only be accessible in that block
	if age2 := 20; age2>=18 {
		fmt.Println("You are an adult")
	} else {
		fmt.Println("You are a child")
	}
	// go doee not have ternary operator, but we can achieve the same result using if else statement
}