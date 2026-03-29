// use to do multithreading in go
// package main

// import (
// 	"fmt"
// 	"time"
// )

// func fn(id int){
// 	fmt.Printf("Task %d is running\n", id)
// }

// func main(){
// 	for i := 0; i< 5000; i++ {
// 		// go fn(i)
// 		go func (id int){
// 			fmt.Printf("Task %d is running\n", id)
// 		}(i) // pass the loop variable as an argument to avoid closure issue
// 	}
// 	// wait for all goroutines to finish
// 	time.Sleep(1*time.Second)
// }

// but using time to hold the main goroutine is not a good practice, we can use sync.WaitGroup to wait for all goroutines to finish
package main
import (
	"fmt"
	"sync"
)

func fn(id int, wg *sync.WaitGroup){
	defer wg.Done() // mark the goroutine as done when it finishes
	fmt.Printf("Task %d is running\n", id)
}

func main(){
	var wg sync.WaitGroup
	for i := 0; i< 50000; i++ {
		wg.Add(1) // increment the WaitGroup counter for each goroutine
		go fn(i, &wg) // pass the WaitGroup pointer to the goroutine
	}
	wg.Wait() // wait for all goroutines to finish

}