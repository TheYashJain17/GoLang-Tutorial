package main

import "fmt"

//This is how we define a struct type keyword then name of the struct and then struct keyword

// Here we can see that first created name of the field then the type of the field
type User struct {
	ID    int
	Name  string
	Email string
	Age   int
}

func main() {

	//In short struct is like interface which we create in typescript to define data model , like inside interface we show like this is the name and this is the type kind of similar here also.

	//Official definition of this would be something like struct group related fields into one type

	user1 := User{Name: "Yash", ID: 1, Email: "yash@gmail.com", Age: 25} //this is how we can use the created struct to put data into it.

	fmt.Println(user1) //logging the whole user data , kind off can say user object

	fmt.Println(user1.Name, user1.Email) //this is how can print needed details from the struct instead of taking whole struct.

	//we can update a value of struct like this

	user1.Age = 30 //so this is how we can update a struct field , as struct is mutuable by default

	fmt.Println("Updated user is", user1)

	user2 := User{Name: "Jain"} //we can only create

	fmt.Println("Partial Data", user2) // so we will only get the name remaining fields would be 0.

	//Now Lets see methods which are attached to the created struct. Check below method created.

	// fmt.Println("User age before increment in without pointer struct", user1.Age) //this is for testing whether the value is changing or not in without pointer value method

	fmt.Println(user1.Intro()) //now here as we can see that we are calling the method upon the struct like it would be directly available for the calling , on the user1 struct which we created and as we have passed the u.name in the method and inside user1 struct user.name is yash so that would be automatically taken and we will see the result in the console.

	// fmt.Println("User age after increment in without pointer struct", user1.Age) //this is for testing whether the value is changing or not in without pointer value method

	fmt.Println("User age before increment", user1.Age)

	user1.Increment() //this will change the original struct value as we are using pointer struct which is directly targetting our real struct

	fmt.Println("User age after increment", user1.Age)
}

/*

This is how we define a method first taking the created struct inside a variable then method name then rest like a normal function , the only difference
between them is like here we are taking the created struct inside a variable which we dont do in functions as you can see below an example of method.

*/

// In this type of  method,  everytime there would be a new copy of the created struct we are not changing the original struct
func (u User) Intro() string {

	// u.Age++ //this will not do anything as this is not the pointer value method so this cannot change our original value
	return fmt.Sprintf("Hey I am The King Of World %s", u.Name)

}

//Now lets see the method which will deal with the original struct and can change the original struct value as this would be pointer struct

func (u *User) Increment() {

	u.Age++ //here we are changing the original age by incrementing that.

}
