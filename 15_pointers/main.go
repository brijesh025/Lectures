package main
import "fmt"

func change (x *int){
	fmt.Println("Value of x in change function before change: ", *x)
	*x = 20
	fmt.Println("Value of x in change function after change: ", *x)
}

func main() {
	var a int = 10
	change(&a)
}