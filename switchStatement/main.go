package main

import (
	"fmt"
	"time"
)

func main() {

	//Lets see Switch statement , this is exactly like the switch statement which we use in js/ts.

	i := 2

	switch i {

	case 1:
		fmt.Println("One", i)
		// break; //if we want we can use this , else there is no need to do so as golang will take care of this.

	case 2:
		fmt.Println("Two", i)

	case 3:
		fmt.Println("Three", i)

	case 4:
		fmt.Println("Four", i)

	case 5:
		fmt.Println("five", i)

	default:
		fmt.Println("Value Doent Exist")

	}

	// so this is like normal switch case statement which we generally use.

	//Inside golang there is a switch statement in which we can pass multiple conditions not just one:-

	switch time.Now().Weekday() {

	case time.Monday, time.Tuesday, time.Wednesday: //here we can see that we are passing multiple conditions , so this is multi condition switch statement
		fmt.Println("Its starting of the week")

	case time.Thursday, time.Friday:
		fmt.Println("Its Mid of the week")
	case time.Saturday, time.Sunday:
		fmt.Println("Its weekend")

	}

}
