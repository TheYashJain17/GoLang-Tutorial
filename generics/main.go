package main

import "fmt"

// func printSlice(slice []string) { //now here we are taking string slice but if we want to deal with int slice then we have to deal with it in another function so this is not a good approach , so for better approach we will use generics.

func printSlice[T string | int](slice []T) { //so this is how we define a generic type and assign that too a parameter we are taking as, we could use any just like we use in js/ts , but using any is not a good practice so we will define the types which we want to allow like i did string | int similar to ts , so now only string and int slice are allowed none other than that.
	// func printSlice[T string | int , V string](slice []T, name V) { // we can also pass multiple generic params like this

	for index, val := range slice {

		fmt.Println("The value is", val, "at index", index)

	}

}

// this is how we define a generic for a function

func main() {

	fmt.Println("GoodBye world")

	nums := []int{23923, 3434, 54, 54, 56, 65, 65}

	stringValues := []string{"yo", "hello", "goodbye", "world"}

	// boolValues := []bool{false, true}

	printSlice(stringValues)

	stack1 := Stack[string]{ //this is how we put values inside the generic struct as we have to tell the compiler that what value we are going to put inside this thats why have to use square brackets and inside that have to define the type.

		elements: stringValues,
	}

	stack2 := Stack[int]{

		elements: nums,
	}

	fmt.Println("Stack 1", stack1)
	fmt.Println("Stack 2", stack2)

	//If we are there many values to make anything generic then we can use comparables keyword that includes all the data types which we can use in comparison to make things easier.

}

type Stack[T string | int] struct { //this is how we can define a generic for a struct , now inside this we can pass both int values as well as string values.

	elements []T
}
