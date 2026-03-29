package main

import (
	"fmt"
	"maps"
)

func main()  {
	newMap := make(map[string]int)
	newMap["one"] = 1
	newMap["two"] = 2
	//if key is not present in the map, it will return the zero value of the value type
	fmt.Println("Map:", newMap)

	//important: way to check if a key is present in the map
	val, ok := newMap["three"]
	fmt.Println("Value:", val)
	fmt.Println("Key present:", ok)

	//use of maps library
	ages := map[string]int{
		"Alice": 30,
		"Bob": 25,
	}
	fmt.Println("Ages:", ages)
	fmt.Println(maps.Equal(newMap, ages))
}