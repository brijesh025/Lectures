package main

import (
	"fmt"
)

// Generic function to print any slice
func PrintSlice[T any](s []T) {
	for _, v := range s {
		fmt.Println(v)
	}
}
func PrintSliceLimited[T int|float64](s []T) {
	for _, v := range s {
		fmt.Println(v)
	}
}
func PrintSliceComparable[T comparable](s []T) {
	for _, v := range s {
		fmt.Println(v)
	}
}

// Generic function to add two values
func Add[T int | float64](a, b T) T {
	return a + b
}

func main() {
	ints := []int{1, 2, 3}
	floats := []float64{1.1, 2.2, 3.3}
	strings := []string{"Go", "Generics", "Demo"}

	fmt.Println("Int slice:")
	PrintSlice(ints)

	fmt.Println("Float slice:")
	PrintSlice(floats)

	fmt.Println("String slice:")
	PrintSlice(strings)

	fmt.Println("Add int:", Add(10, 20))
	fmt.Println("Add float:", Add(1.5, 2.5))
}