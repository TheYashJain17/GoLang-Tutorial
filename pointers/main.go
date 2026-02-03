package main

import "fmt"

func main() {

	//Pointer is like storing the memory address of a value.

	//&x -> this means address of x (makes a pointer). // this will give us the address of the value not the actual value
	//*x -> dereference , it means this will give us the actual value which we can read and change

	// Lets see how both of them works together

	score := 10 //first here we are creating a normal variable.

	fmt.Println("before", score) //logging it

	addScore(&score) //calling the function and passing the variable inside it but not the actual variable but the address of the score, now go inside function

	fmt.Println("after", score) //now here we will get the updated value evenn without returning it from the function.
}

func addScore(score *int) { //now here we are recieving the address of the variable which we want to change , so for reading the actual of the variable or to change it we have to dereference it so that it can be converted to human readbale form

	fmt.Println(score) //if we try to log this without dereferening we will get the address of this which will look like this 0x1400000e0c0 not 10 20 or 30,

	*score += 10 //now here we are finally changing the value of the variable we recieved as address and used as dereference , but as it is a dereference we cannot update the variable directly instead we will use dereferenced variable and then can change it successfully. Even for reading it also we have to do the same thing , like we can see in the above line that if we dont do dereference we will get the address not the actual value.

}
