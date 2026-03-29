package main
import "fmt"
func processIt(x,y int) func() int {
	return func () int {
		return x+y
	}
}
func main()  {
	// returning a function from another function
	f := processIt(5, 10)
	fmt.Println(f())

	//returning multiple value form a function
	fn:= func (x,y string) (string, string, bool){
		return x, y, (x == y);
	}
	fmt.Println(fn("Hello", "World"))
}