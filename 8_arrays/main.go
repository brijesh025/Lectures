package main
import "fmt"
// fixed size collection of elements of the same type
// memory is allocated for the entire array at compile time
// constant access time for elements
func main() {
	// creating an array of integers
	var arr [5]int = [5]int{1, 2, 3, 4, 5}
	fmt.Println("Array:", arr)
	// accessing elements of the array
	fmt.Println("First element:", arr[0])
	fmt.Println("Last element:", arr[4])
	// modifying elements of the array
	arr[0] = 10
	fmt.Println("Modified array:", arr)
	// getting the length of the array
	fmt.Println("Length of array:", len(arr))
	//to declare in single line
	array := [3]string{"Go", "Python", "Java"}
	fmt.Println("Array:", array)

	// 2D array
	var matrix = [2][3]int{{1, 2, 3}, {4, 5, 6}}
	fmt.Println("2D Array (Matrix):", matrix)
}