package main

import (
	"math/rand"
	"fmt"
	"time"
)


func process(ch chan int){
	// fmt.Println("Processing number: ", <-ch) // receive data through channel
	for num := range ch{
		fmt.Println("Processing number: ", num)
		time.Sleep(time.Microsecond)
	}
}

func task(done chan bool){
	defer func(){
		done <- true //send signal that the task is done
	}()
	fmt.Println("Task is running...")
}

func emailSender(emailChan <-chan /*can only be used for receiving */ string, done chan<- /*can only be used for sending */ bool){
	defer func(){
		done <- true // send signal that the email sender is done
	}()
	for email := range emailChan { // receive email addresses from the channel until it is closed
		fmt.Println("Sending email to: ", email)
		time.Sleep(time.Millisecond*500) // simulate time taken to send an email
	}
}
func main(){
	// A. unbuffered channels -> at a time only one value can be in the channel, if a goroutine tries to send a value to the channel while another goroutine is already sending or receiving a value, it will block until the channel is available
	// a channel is a pipe thorough which go routines send and recive data, we can use channels to communicate between go routines and synchronize them
	ch := make (chan int)
	fmt.Println(ch)
	// Goroutine A  ----send---->  [ CHANNEL ]  ----receive---->  Goroutine B
	go func ()  {
		ch <- 25 //send data through channel
	}()
	x := <- ch //recieve data from channel, this will block until data is available
	fmt.Println(x) 

//  B.
	numchan := make(chan int)
	go process(numchan);
	// numchan <- 42 // send data to the process function through channel
	// time.Sleep(time.Second*2)
	for i := 0;i<100;i++{
		numchan <- rand.Intn(1000) // send random numbers to the process function through channel
	}

//  C.
	done := make(chan bool)
	go task(done)
	<-done //recieve the value from channel to block this main function until the task is done

// D. buffered channels -> a channel with a buffer can hold a certain number of values before it blocks, this allows for more flexibility in communication between goroutines, as one goroutine can send multiple values to the channel without blocking, while another goroutine can receive those values at its own pace
	bufch := make(chan int, 5) // create a buffered channel with a capacity of 5
	bufch <- 1
	bufch <- 2
	bufch <- 3
	bufch <- 4
	bufch <- 5
	fmt.Println("Buffered channel length: ", len(bufch))
// E. que system using channels
	emailChan := make(chan string, 100)
	doneSending := make(chan bool)

	go emailSender(emailChan, doneSending)
	for i := 0 ; i< 100; i++ {
		emailChan <- fmt.Sprintf("%d@gmail.com",i);
	}
	fmt.Println("All emails sent to channel")
	close(emailChan) // close the channel to signal that no more emails will be sent
	<-doneSending // wait for the email sender to finish
// F. handling multiple channels using select statement
	// select statement allows a goroutine to wait on multiple communication operations, it blocks until one of the operations is ready, and then executes the corresponding case
	ch1 := make(chan string)
	ch2 := make(chan string)
	go func() {
		time.Sleep(time.Second*2)
		ch1 <- "Message from channel 1"
	}()
	go func() {
		time.Sleep(time.Second*1)
		ch2 <- "Message from channel 2"
	}()	
	for i := 0; i < 2; i++ {	
		select {
		case msg1 := <-ch1:
			fmt.Println("Received: ", msg1)
		case msg2 := <-ch2:
			fmt.Println("Received: ", msg2)
		}
	}
} 