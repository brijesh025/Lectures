package main
import "fmt"

func main(){
	//integer
	fmt.Println(1)
	//float
	fmt.Println(1.5)
	//string
	fmt.Println("hello world")
	//boolean
	fmt.Println(true)
	//variable --> must be used, can also be used with var keyword which uses type inference
	// types need to be given when variable is only declared but not initialized
	var name string = "golang"
	fmt.Println(name)
	//short variable declaration
	age := 10
	fmt.Println(age)
	//const --> cannot be changed, must be initialized at declaration, can only be of simple types (boolean, number, string)
	// constant can not be assigned again
	const pi = 3.14
	fmt.Println(pi)
	//constant group
	const (
		a = 1
		b = "hello"
		c = 3
	)
	fmt.Println(a, b, c)
}