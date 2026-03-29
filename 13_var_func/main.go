package main
import "fmt"
func add (nums ...int) int{
	sm := 0
	for i := 0;i<len(nums);i++{
		sm += nums[i]
	}
	return sm
}

func print (args ...interface{}) {
	for _, arg := range args {
		fmt.Println(arg)
	}
}

func main()  {
	fmt.Println(add(1, 2, 3, 4, 5))
	arr := []int{10, 20, 30}
	fmt.Println(add(arr...))

	print("Hello", 123, 3.14, true)
}