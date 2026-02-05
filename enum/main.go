package main

import "fmt"

//To define enum in the golang , there is no enum keyword in the golang instead we have to define it like this

type OrderStatus int //so first we have to define it like this

const ( //then have to use const keyword with round brackets to define the enum
	Recieved OrderStatus = iota //iota is predeclared integer type, this is basically an integer which will keep on increasing starting from 0.
	Confirmed
	Prepared
	Delivered

	//Now because of iota , if we hover on any of the above values , an integer value has been assigned to them automatically so we dont have to specifically provide value to everyone of them , thats why used iota.
)

//This was for the int type , we can also define string type like this

type OrderStatusValue string

const (
	Ordered              OrderStatusValue = "ordered"
	Waiting                               = "waiting"
	SuccessullyDelivered                  = "successfully deliverd"
)

func main() {

	//Enum means enumerated types

	// changeOrderStatus(Confirmed) //this is how we can pass the value here , and when we will print this we will get 0,1 as per the declaration in the enum.

	changeOrderStatus(SuccessullyDelivered) //now this will not give us the int value but the actual string value which we defined in the enum

}

func changeOrderStatus(status OrderStatusValue) { //this is not the correct way to do so as we know it is not good to pass string as like this , to maintain consistency we should follow enum approach that would be consistent as well as professional

	fmt.Println("Changing Order Status to", status)

}
