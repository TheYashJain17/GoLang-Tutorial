package main

import "fmt"

func main() {

	result := divide(20, 2)

	fmt.Println(result)

	total := addManyNumbers(93043, 45, 45, 45, 4, 655, 65, 76, 78, 68, 7, 87) //instead of passing the params like this we can directly pass a slice.

	totalNumberSlice := []int{343, 545, 6, 56, 7, 67, 904950454, 455, 4, 534343, 43, 43, 43, 5, 6, 576, 7, 678}

	totalWithSlice := addManyNumbers(totalNumberSlice...) //here we are directly passing the list just with spread operator.

	fmt.Println("The total we are getting is", total)
	fmt.Println("The total we are getting is", totalWithSlice)

	//Lets see the anonymous functions in golang

	res1 := func(a int) int {

		return a * 2

	} //this is our anonymous function as we have not defined any name here and storing it inside a variable

	fmt.Println(res1(90))

	//There is another way of using anonymous function also which is also known as IIFE :- Immediately Invoked Function Expression.

	res2 := func(a int, b int) int {

		return a * b

	}(34, 546) // so all of is same , what we did is just immediately invoked this function with values inside this so now later we dont have to provide values and we can just simply call the function or the variable inside which we stored the function.

	fmt.Println("IIFE Result", res2)

}

func addTwoNumbers(a int, b int) int { //this is how we defind the return type of a function

	return a + b

}

func sumAndProduct(a int, b int) (int, int) { //if there are multiple values which we have to return through function then this is how we do so

	return a + b, a * b //here we are returning them no need of any kind of braces no round no curly nothing just directly put the value , we could have stored this in a variable and then would have return this but this is also fine.

}

//There is something known as named return values inside which we ðeclare the variables while defining the return type of function

func divide(a int, b int) (result int) {

	result = a / b

	return //here we pass empty return no need of explicitly return the variable , as named variables automatically gets return.

}

//If we have to take n number of params of same type like we want dynamic params no definite number , then we can do so like this with the help of spread operator this is like passing a list inside the function as params.

func addManyNumbers(nums ...int) int {

	var total int

	for _, val := range nums { //iterating over the list so that can extract every value and can add them up.

		total += val

	}

	return total

}
