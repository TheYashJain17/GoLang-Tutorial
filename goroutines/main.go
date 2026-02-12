package main

import (
	"fmt"
	"time"
)

func main() {

	//What is concurrency
	/*

		It means doing multiple tasks in such a way that they can overlap in time.

		overlap means -> lets suppose there are taskA and taskB so when taskA is happening , could be anything like db call or anything , TaskB can run.

	*/

	//Difference between concurrency and parallelism

	/*

		concurrency means overlapping means dealing with multiple tasks at once
		Whereas ,
		parallelism means executing multiple tasks at the exact same time.

		Golang code can be concurrent without being parallel

	*/

	//Why do we need concurrency in Real life

	/*

		Lets say we are doing IO Bound tasks like DB Queries , calling microservices or waiting for timers or retries so these things are slow and we need
		to wait , so here concurrency can help us overlap.

		For Ex :- Lets say we have a backend service and we are calling 3 services at once


	*/

	//Not To Use Concurrency

	/*

		When we are building simple projects or doing simple tasks then there is no need for concurrency.

	*/

	//What is Goroutine

	/*

		Concurrent Execution of the function.

	*/

	start := time.Now()

	//Go routine A

	go func() { //this is how we define a goroutine in golang just use go keyaord , here we are using anonymous function

		time.Sleep(300 * time.Millisecond) //here we are intentioanlly making code wait for 300 milliseconds

		fmt.Println("Goroutine A: Finished Simulated API At", time.Since(start)) //after 300 seconds print this

	}()

	//Go routine B
	go func() {

		time.Sleep(150 * time.Millisecond) //here we are intentioanlly making code wait for 150 milliseconds

		fmt.Println("Goroutine B: Finished Simulated API At", time.Since(start)) //After 150 seconds print this

	}()

	fmt.Println("main: started two gorotuines at", time.Since(start))

	fmt.Println("main: doing step 1", time.Since(start))

	time.Sleep(100 * time.Millisecond)

	fmt.Println("main: doing step 2", time.Since(start))

	time.Sleep(100 * time.Millisecond)

	fmt.Println("main: doing step 3", time.Since(start))

	time.Sleep(500 * time.Millisecond)

	fmt.Println("main: exiting at", time.Since(start))

	/*

		Lets try to understand the execution of above code.

		Main function doesnt wait for the execution of the goroutines.

		So main function will just directly fire the goroutines without even waiting for them

		so the first console would be :- "main: started two gorotuines at" , because main function will directly reach here
		After that  we will get "main: doing step 1"
		Now here system will wait for 100 milliseconds
		Then will print main: doing step 2
		Now here again there is waiting for 100 milliseonds so in the mean time
		main will print Goroutine B: Finished Simulated API At because till now 150 seconds have been passed After this
		now main will print main: doing step 3
		And after this we will see Goroutine A: Finished Simulated API At as 300 have been passed
		And finally we see main: exiting at as there was a sleep of 500 milliseconds

		So the order of execution would be

		main: started two gorotuines at
		main: doing step 1
		main: doing step 2
		Goroutine B: Finished Simulated API At
		main: doing step 3
		Goroutine A: Finished Simulated API At
		main: exiting at


		Just run the code you will see exactly this output

		Must be wondering why we are using sleep , we are using sleep to see the result of the go routines we are using , as we know main function
		doesnt wait for the go routines because main function itself is a goroutine , so we have to manually wait for the go routines to see the result
		thats why we have wait groups in the golang , but for now we are using time.sleep so that main function can wait and we can see the result.
		If we wont put the time.sleep go routines will fire as soon as we will run the code but main function execution will be completed so we wont
		see any result as upon the completion of main function all the GoRoutines will be killed.

		Lets see another example with a for loop

	*/

	for i := 0; i <= 10; i++ {

		go fmt.Println("Performing task", i)

	}

	time.Sleep(20 * time.Millisecond)

	/*

		Here we are using a for loop to understand more about goroutines , if we normally run this so we will 0-10 count in sequence , because it is
		running one by one means in blocking io model , but if we put go in front of it and obviously have to use time.sleep to wait for the result
		and now when we see the result , we will see that the order is disturbed now it is not in sequence and this is because now go is firing all the
		goroutines concurrently thats why there is no sequence now as now running in non blocking model.

	*/

}
