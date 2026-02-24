// package main

// import (
// 	"fmt"
// 	"time"
// )

// func main() {

// 	//We can understand channels as sockets in nodejs , like we send something from one side then recieve it from another side , can understand something like this.

// 	// So its like a pipe which helps us send data between 2 goroutines, like we emit something from 1 goroutine and can recieve into another goroutine.

// 	// this is sending value to a channel :- channelName <- value this is how we send a value into a channel
// 	//this is recieving value from a channel :- variableName := <- channelName this is how we recieve a value from channel

// 	type User struct {
// 		Id   int
// 		Name string
// 	}

// 	//This is how we defined a unbuffered channel with the help of make keyword and now this channel carries the values of the User struct we created above.
// 	ch := make(chan User)

// 	go func() {

// 		time.Sleep(200 * time.Millisecond)

// 		ch <- User{Id: 100, Name: "yash"}

// 	}()

// 	fmt.Println("Main is waiting to receive the user")

// 	user := <-ch

// 	fmt.Println("Main got the user", user)

// 	//Now lets see buffered channel , buffered channel is like unbuffered channel + capacity.

// 	jobs := make(chan string, 2) //here 2 means that this channel can store 2 jobs without a reciever , here 2 is the capacity of the channel.

// 	go func() {

// 		fmt.Println("producer: Sending job-1")

// 		jobs <- "Job1" //here we can pass 1 because we have provide space as 2 while making the channel

// 		fmt.Println("producer: Sending job-2")

// 		jobs <- "Job2" //here we can pass 2 because we have provide space as 2 while making the channel so after adding we still have some space left

// 		fmt.Println("producer: Sending job-3")

// 		jobs <- "Job3" // now when we going to add the 3 it will wait till reciever will start receiving the values we are sending through channel as there was space for only 2 in the channel.

// 		fmt.Println("producer: done sending all the jobs")
// 		close(jobs)

// 	}()

// 	for job := range jobs {

// 		fmt.Println("consumber got", job)

// 		time.Sleep(300 * time.Millisecond)

// 		fmt.Println("consumer finished", job)

// 	}

// 	fmt.Println("All jobs are completed")

// 	// numChan := make(chan int)

// 	// go processNum(numChan)

// 	// for {

// 	// 	numChan <- rand.Intn(100)

// 	// }

// 	/*UnBuffered channels are blocking and can send 1 item at a time and the channel will be blocked till the time
// 	value is recieved , so it is kinda slow as it will consume time
// 	But incase buffered channels we can define the number of items we want to be executed a single like 100 so after sending 100 items
// 	in the channel then only it will gonna block so thats how this consume less time.
// 	*/

// 	// Now lets see how to implement a QUE system with buferred channels.

// 	emailChan := make(chan string, 100) //here we created a buffered channel which has a size of 100 means it can store 100 items without blocking

// 	doneChan := make(chan bool) //then we created another channel to mark the done thing.

// 	go emailSender(emailChan, doneChan) //calling our function which we created in the goroutine.

// 	for i := 0; i < 100; i++ { //here keeping it 100 , if we will increase the value then those values which are greater than the size of the channel we created will be blocking.

// 		emailChan <- fmt.Sprintf("%d@gmail.com", i) //fmt.sprintf gives us the power to edit a string , kind of template literal not exactly like this but kind off , here we are looping till 100 and passing all the values inside our channel.

// 	}

// 	fmt.Println("Done sending all emails")

// 	close(emailChan) //closing the channel is really important else we will get a deadlock error

// 	<-doneChan //finally geting the value from channel, this will stop the main function for us without the waitgroup as soon as we will get a true value the main function will gonna exit.

// }

// func processNum(channel chan int) {

// 	for num := range channel { //range on buffered channels cause infinite loop

// 		fmt.Println("The value we are getting from channel is", num)

// 		time.Sleep(100 * time.Millisecond)

// 	}

// }

// func emailSender(emailChan chan string, doneChan chan bool) {

// 	defer func() { doneChan <- true }() //this will be called at the very end after everything is done here so that can send true value and that value result in exiting of the main function.

// 	for email := range emailChan { //we are ranging over the channel we are passing inside this function , using range over buffered channels means infinite iteration therefore it is neccesarry to close the channel else will get the deadlock.

// 		fmt.Println("Sending email to", email) //simply printing the values.

// 		// time.Sleep(time.Millisecond) // if want can put time.sleep to slowly see the things else everything would be done in micro seconds because using go routines.

// 	}

// }

package main

import "fmt"

func main() {

	emailChan := make(chan string, 10)

	doneChan := make(chan bool)

	/*

		Here one important thing is , always start the consumer before producer which means go emailSender(emailChan, doneChan) this is our consumer

		so this should already be present when we are producing data and sending inside our channel.

		If this is not the case and when we are taking buffer size as well as the data sending inside the channel of the same size then there is no issue
		but lets say we created a channel with space 10 and we are pushing data inside it of 100 and our consumer is stated after producer in that
		scenario we will get a deadlock , like in in this scenario

		for i := 0; i < 100; i++ {

			emailChan <- fmt.Sprintf("%d@gmail.com", i)

		}

		go emailSender(emailChan, doneChan)

		here we are calling the consumer function later thats why we will get a deadlock , because there wont be any reciever for receiving the data

		so always keep in mind to keep the consumer ready before producer

		go emailSender(emailChan, doneChan)

		for i := 0; i < 100; i++ {

			emailChan <- fmt.Sprintf("%d@gmail.com", i)

		}

		Like this

	*/

	go emailSender(emailChan, doneChan)

	for i := 0; i < 100; i++ {

		emailChan <- fmt.Sprintf("%d@gmail.com", i)

	}

	fmt.Println("Done sending all the emails")

	close(emailChan)

	<-doneChan

}

// func emailSender(emailChan chan string, doneChan chan bool) {
func emailSender(emailChan <-chan string, doneChan chan<- bool) { // if we want to increase the type safety here like in case of channels we can specially define the type of channel like whether the channel is send only channel or is it receive only channel , this could be specify simply ny the approach we follow to put a value inside a channel and to extract a value from the channel so if we are writing chanName <- chan string so this means we can only extract the value from the channel so it is a receive only channel similarly if we write chanName chan <- boolean so it means this is a send only channel which means we can only put value inside this channel , this just helps us to make some errors just type safety thing.

	// defer doneChan <- true  cannot directly do this because defer should be use with functions calls

	defer func() { doneChan <- true }() //therefore creating anonymous function for entering the value in the channel and then using defer

	for email := range emailChan {

		fmt.Println("Sending email to", email)

	}

}

/*

Above is the clean implementation of the QUE system we created ,everything is same as defined above

*/
