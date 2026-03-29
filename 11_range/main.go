package main
import "fmt"
func main()  {
	// using range to iterate over a slice
	slice := []int{1, 2, 3, 4, 5}	
	for i, v := range slice {
		fmt.Printf("Index: %d, Value: %d\n", i, v)
	}

	boy  := map[string]string{
		"name": "John",
		"age": "30",
	}
	for key, value := range boy {
		fmt.Printf("key: %s, val: %s \n", key, value)
	}

	for k , v := range "brijesh singh" {
		fmt.Printf(" %d, %c \n", k, v)
	}
}