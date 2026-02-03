package main

import (
	"strconv"
)

func main() {

	//In golang functions returns errors as values and not as exception like we catch them in js with try catch that doesnt happen here

	/*
		Here we are going to deal with it like :-

		val , err := someFunction();

		if err != nil{

			fmt.Println(err)

		}
	*/

}

func checkingThrowError(s string) (int, error) {

	v, err := strconv.Atoi(s)

	if err != nil {

		return 0, err //in case of int we are passing 0 else it could be nil with some other cases

	}

	return v, nil //now here finally returning the value and error as nil;

	// So thats how we throw error.

}
