package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {

	//Waitgroup helps us to prevent the main function completing its execution , so we dont have to use time.sleep , because this is the official and good way to do so.

	/*

		Lets understand this better with the help of an example.

	*/

	var wg sync.WaitGroup

	wg.Add(3) //Add Property tells the system that for how many Goroutines main function function has to be stopped from exectuion.

	go func() {

		defer wg.Done() //using defer so that after everything is done , this done should be called indicating that this go routine is done

		fmt.Println("Task 1")

		time.Sleep(150 * time.Millisecond) //simulating network/db call thats why put this here , work can be done without this also

		fmt.Println("Task 1 is now done")

	}()
	go func() {

		defer wg.Done()

		fmt.Println("Task 2")

		time.Sleep(250 * time.Millisecond)

		fmt.Println("Task 2 is now done")

	}()
	go func() {

		defer wg.Done()

		fmt.Println("Task 3")

		time.Sleep(190 * time.Millisecond)

		fmt.Println("Task 3 is now done")

	}()

	fmt.Println("main: waiting for all the tasks to finish")

	wg.Wait() //now atlast putting this here to tell the main function to wait, this will wait till all the Goroutines are done. this would be blocked till that time after that will be unblocked.

	fmt.Println("main: All Tasks are now finished")

	/*
		main: waiting for all the tasks to finish
		Task 3
		Task 1
		Task 2
		Task 1 is now done
		Task 3 is now done
		Task 2 is now done
		main: All Tasks are now finished

		getting this as output because Goroutine is firing at the same time as we have read about them therefore there is no sequence and as soon
		time is getting over and job is getting done , we are seeing the result.


	*/

}
