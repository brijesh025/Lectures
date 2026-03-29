package main
import "fmt"
func main()  {
	// creating a slice of integers
	slice := []int{1,2,3,4,5}
	fmt.Println("Slice:", slice)
	// accessing elements of the slice
	fmt.Println("First element:", slice[0])
	// length of the slice
	fmt.Println("Length of slice:", len(slice))
	// modifying elements of the slice
	slice[0] = 10
	fmt.Println("Modified slice:", slice)

	// make function to create a slice with specified length and capacity
	newSlice := make([]int, 5, 10)
	// here first argument is the type of elements, second is the length of the slice, and third is the capacity of the slice
	fmt.Println("New slice:", newSlice)
	fmt.Println("Length of new slice:", len(newSlice))
	fmt.Println("Capacity of new slice:", cap(newSlice))

	// appending elements to a slice
	slice = append(slice, 6, 7)
	fmt.Println("Appended slice:", slice)
	fmt.Println("Length of appended slice:", len(slice))
	fmt.Println("Capacity of appended slice:", cap(slice))

	// slicing a slice
	subSlice := slice[1:4] // creates a new slice from index 1 to 3
	fmt.Println("Sub-slice:", subSlice)

	//2d slice
	twoDslice := [][]int{{1,2,3}, {4,5,6}}
	fmt.Println("2D slice:", twoDslice)

	newTwoDslice := make([][]int, 2, 5)
	fmt.Println("New 2D slice:", newTwoDslice)
}