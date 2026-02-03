package main

import (
	"errors"
	"fmt"
)

func main() {

	/*

		We can understand defer as a clean up function, like after certain completion of tasks we need some cleanups like closing of connection or
		Its lke closing something at the very end, like we are doing DB operations and the very end after the function execution we want to close it
		or it could be anything like there is a cleanup function in the useEffect we can understand it like this
		but obviously different from it.
		So Lets see it more clearly.

	*/

	//success case

	fmt.Println("Success case")

	if err := doWork(true); err != nil {

		fmt.Println(err)

	}

	//error case
	fmt.Println("Failed case")

	if err := doWork(false); err != nil {

		fmt.Println(err)

	}

	/*

		So in both the cases the defer will run first run the function description then come back here
		in success case defer will run at the very end as you can check by running the code

		In failure case defer will run early in compaarison of success case as it will not run at the very end , it will return early.

	*/

}

func doWork(success bool) error {

	fmt.Println("Start Message: Resouce Accquired")

	defer fmt.Println("End Message: Cleanup Resource Released") //here the defer guarntees that it will gonna every single time doesnt matter there is a success or failure, it will run every single time.

	if !success {
		return errors.New("Something went wrong")
	}

	fmt.Println("Doing Something Important")
	fmt.Println("Work Completed")

	return nil

}
