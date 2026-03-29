package main

import (
	"fmt"
	"sync"
)

type post struct{
	views int
	mu sync.Mutex
}

func (p *post) increment(wg *sync.WaitGroup){
	func (){
		defer wg.Done() // defer wg.Done() ensures that the WaitGroup counter is decremented when the function completes
		p.mu.Unlock()
	}()
	p.mu.Lock()
	p.views++;
	
}

func main(){
	p := post{views: 0}
	// p.increment()
	var wg sync.WaitGroup
	for i:=0; i<10000; i++{
		wg.Add(1)
		go p.increment(&wg)
	}
	wg.Wait()
	fmt.Println(p.views)
}