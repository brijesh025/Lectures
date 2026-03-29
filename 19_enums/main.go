package main
import "fmt"

const (
	// iota is a predeclared identifier that represents successive untyped integer constants. It is reset to 0 whenever the reserved word const 
	// appears in the source and increments after each const specification in the same block.
	received = iota // 0
	processing // 1
	shipped // 2
	delivered // 3

)

func changingStatus(status int) string {
	switch status {
	case received:
		return "Received"
	case processing:
		return "Processing"
	case shipped:
		return "Shipped"
	case delivered:
		return "Delivered"
	default:
		return "Unknown"
	}
}


func main()  {
	fmt.Println(changingStatus(received))
	fmt.Println(changingStatus(processing))
	fmt.Println(changingStatus(shipped))
	fmt.Println(changingStatus(delivered))
}