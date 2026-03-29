package main
import "fmt"
import "time"
func main()  {
	// using switch statement to check age group
	 age := 10
	 switch age {
	 case 0,1,2,3,4,5,6,7,8,9:
		 fmt.Println("You are a child")
	 case 10,11,12,13,14,15,16,17:
		 fmt.Println("You are a teenager")
	 default:
		 fmt.Println("You are an adult")
	 }

	 //using variable in case statement
	 crntTime := time.Now().Hour()
	 switch{
		case crntTime<12:
			fmt.Println("Good morning", crntTime)
		case crntTime>12 && crntTime<18:
			fmt.Println("Good afternoon", crntTime)
		default:
			fmt.Println("Good evening", crntTime)
	 }
	 //using function in case statement
	 whatType := func (i any){
		switch val:=i.(type){
		case int: 
			fmt.Println("This is an integer",val)
		case float64:
			fmt.Println("This is a float",val)
		case string:
			fmt.Println("This is a string",val)
		}
	 }
	 whatType(42)
	 whatType(3.14)
	 whatType("Hello, Go!")
	 //i.(type) works only in switch statement, it is used to check the type of variable, it can be used with any type of variable
	 //to print type
	 var x = 56
	 fmt.Printf("Type of x: %T\n", x)
}