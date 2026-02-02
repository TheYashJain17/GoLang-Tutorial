package main

import "fmt"

func main() {

	//map in golang is just like a key value pair which we also use in js.

	ages := map[string]int{

		"yash": 25,
		"raj":  55,
		"jain": 100,
	} //so as we can see this like a object or record we can we define in typescript and we cannot provide duplicate key as key should be unique.

	fmt.Println(ages) //this will print all the keys and values

	//For Printing Value like by targetting a particular key we can do it like this :-

	fmt.Println("The age of raj is", ages["raj"]) //this is how we targets a particular key in a map to fetch particular value.

	//We can get the length of the map also by applying len() property as we do in slices.

	fmt.Println("The length of ages mapping is", len(ages))

	data := make(map[string]string) //this is how we can create a map with make keyword , as if we dont provide values immediately then we can create a map with make keyword.

	data["go"] = "lang" //as a string is mapped to string // this is how can we assign values in map.

	fmt.Println("The data is", data)

	//we can also make an empty map like this

	var data2 map[string]string //if we try to create a map like this , this will create a nill mapping and if the mapping is nil

	// data2["checking"] = "data" //we cannot assign value like this as it will give us an error , for this working we need to use make keyword

	data2 = make(map[string]string)

	data2["checking"] = "data" //now this will work fine , if we try to assign the data without doing make map thing then we will get error.

	fmt.Println("Checking data2", data2)

	//If we want to delete a key from the map then we can do it like this :-

	users := map[string]string{

		"yash": "jain",
		"raj":  "jain",
		"jain": "yash",
	}

	fmt.Println("Before Deletion", users)

	delete(users, "yash") //so this is how we can delete a key from the mapping , first parameter is the mapping itself and second parameter is the key name which we want to delete.And if we try to delete a key which is not present inside the mapping it will gonna do nothing we wil not get any error.

	fmt.Println("after Deletion", users)

	points := map[string]int{

		"a": 10,
		"b": 0, //this is a valid value as value is 0 but key is present here.
	}

	fmt.Println("The point A value is", points["a"])
	fmt.Println("The point B value is", points["b"])
	fmt.Println("The point C value is", points["c"]) //this points["c"] is not a valid value as value here also is 0 but the key doesnt present inside the mapping. as we already discussed this will not give us any error and we will get 0 as the value.

	/*

		As we see above that in case the value is 0 and present inside the mapping then it is valid value , but if the key doesnt exist in the mapping it will
		still give us value as 0 , so it si difficult to distinguish that which is a valid key and which is not as in case of not present of key we are getting
		value is 0 not any error , so to solve this we have another thing in the golang, lets check it.

	*/

	valB, okB := points["b"]

	fmt.Println("the value of point b is", valB, "and is point b valid", okB)

	valC, okC := points["c"]

	fmt.Println("the value of point c is", valC, "and is point b valid", okC)

	/*

		So now this okay value check , where we can get the value of the key and a boolean stating whether the key we are checking is valid or not
		So when we run above case we would be able to see that value of b is 0 but the boolean is true and in case of the value is still 0 but the boolean
		is false , which means the c key doesnt exist in the mapping, so thats how we can check whether a key exist in a mapping or not.

	*/

	//Similarly this is how we can put it in a if else condition

	if val, ok := points["c"]; ok { //this is how we are checking for it

		fmt.Println("the key is valid and the value is", val)

	} else {

		fmt.Println("the key is invalid")

	}

	//If we want we can run a for loop on the mapping just like we do in the slices like for range loop

	var totalMarks int

	for index, value := range map[string]int{ //just like slices we can run a loop on the maps.
		// for _, value := range map[string]int{ //if we dont want index , we can use _ in place of it.

		"eng":   903,
		"hindi": 298,
		"maths": 345,
	} {

		fmt.Println("for index", index, "the value is", value)

		totalMarks += value

	}

	fmt.Println("The total marks we are getting are", totalMarks)

}
