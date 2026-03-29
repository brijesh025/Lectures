// no while loop in go, but we can use for loop to achieve the same result
package main
import "fmt"

func main()  {
	i:= 0;
	for i<=5 {
		fmt.Println(i)
		i++
	}
	for j:=0 ; j<5 ; j++ {
		fmt.Println(j)
	}
	for k:= range 5 {
		fmt.Println(k)
	}
}