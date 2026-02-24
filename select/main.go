package main

import (
	"fmt"
	"time"
)

func main() {

	// So basically the select statement is like switch statement particularly for channels.

	// it lets a goroutine wait on multiple channels operations at once , lets understand this better with an example.

	resultChan := make(chan string)

	go func() {

		time.Sleep(500 * time.Millisecond)

		resultChan <- "worker: success"

	}()

	timeoutChan := time.After(250 * time.Millisecond)

	select {

	case res := <-resultChan:
		fmt.Println("main: got the result", res)
	case <-timeoutChan:

		fmt.Println("main: timeout happened")

	}

	fmt.Println("main: Work Is Done")

	/*

		so in short basically this is also doing same thing which a switch case statement does whichever case will be satisfied , the task associated
		with it will be executed.

		So here in this case there is a goroutine which sending a result into the channel after 500 miliseconds whereas there is a timeout channel inside
		which we are sending value after 250 milliseconds so timeout channel will give us result first so we will see the print statement accordingly
		if we reduce the time of result chan we will see the print statement accordingly , just keep in mind here select statement is to handle
		multiple channels , it will wait and hold the execution of main function till get the result doesnt matter getting from where
		So this is how we listen on multiple channels.

	*/

}
