package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {

	//We can understand channels as sockets in nodejs , like we send something from one side then recieve it from another side , can understand something like this.

	// So its like a pipe which helps us send data between 2 goroutines, like we emit something from 1 goroutine and can recieve into another goroutine.

	// this is sending value to a channel :- channelName <- value this is how we send a value into a channel
	//this is recieving value from a channel :- variableName := <- channelName this is how we recieve a value from channel

	type User struct {
		Id   int
		Name string
	}

	//This is how we defined a unbuffered channel with the help of make keyword and now this channel carries the values of the User struct we created above.
	ch := make(chan User)

	go func() {

		time.Sleep(200 * time.Millisecond)

		ch <- User{Id: 100, Name: "yash"}

	}()

	fmt.Println("Main is waiting to receive the user")

	user := <-ch

	fmt.Println("Main got the user", user)

	//Now lets see buffered channel , buffered channel is like unbuffered channel + capacity.

	jobs := make(chan string, 2) //here 2 means that this channel can store 2 jobs without a reciever , here 2 is the capacity of the channel.

	go func() {

		fmt.Println("producer: Sending job-1")

		jobs <- "Job1" //here we can pass 1 because we have provide space as 2 while making the channel

		fmt.Println("producer: Sending job-2")

		jobs <- "Job2" //here we can pass 2 because we have provide space as 2 while making the channel so after adding we still have some space left

		fmt.Println("producer: Sending job-3")

		jobs <- "Job3" // now when we going to add the 3 it will wait till reciever will start receiving the values we are sending through channel as there was space for only 2 in the channel.

		fmt.Println("producer: done sending all the jobs")
		close(jobs)

	}()

	for job := range jobs {

		fmt.Println("consumber got", job)

		time.Sleep(300 * time.Millisecond)

		fmt.Println("consumer finished", job)

	}

	fmt.Println("All jobs are completed")

	numChan := make(chan int)

	go processNum(numChan)

	for {

		numChan <- rand.Intn(100)

	}

	/*UnBuffered channels are blocking and can send 1 item at a time and the channel will be blocked till the time
	value is recieved , so it is kinda slow as it will consume time
	But incase buffered channels we can define the number of items we want to be executed a single like 100 so after sending 100 items
	in the channel then only it will gonna block so thats how this consume less time.
	*/

}

func processNum(channel chan int) {

	for num := range channel {

		fmt.Println("The value we are getting from channel is", num)

		time.Sleep(100 * time.Millisecond)

	}

}
