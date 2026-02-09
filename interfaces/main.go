package main

import "fmt"

// This is how we define a interface
type paymenter interface { //the naming convention which is usually gets followed is like attaching a "er" in the name like if we are making it payment related therefore it is paymenter , like lets suppose if would be making for logging the data then it would be logger , like this.

	payAmount(amount float32) //method inside the interface

}

type Payment struct {
	// gateway Stripe // like this name a variable and make it of type whatever you want to
	// gateway Stripe //here you can see we have hardcoded the type of the variable like the variable should only be of type Stripe struct or type Razorpay struct , but that shouldnt be the case else we would get many issues when changing to another service if we want to like we are facing right now.
	gateway paymenter // to solve the above issue , instead of passing a struct type as hardcoded value we will pass the interface here

}

func (p Payment) makePayment(amount float32) {

	// paymentGateway := Razorpay{} // instead of generating the instance everytime , the good practice is to put this in the struct and get it from there
	// paymentGateway := Stripe{}

	p.gateway.payAmount(amount) //then we have the access of teh struct so use that and do it like this

}

type Razorpay struct {
}

func (r Razorpay) pay(amount float32) {

	fmt.Println("Making payment using razorpay , the amount is", amount)

}

type Stripe struct {
}

func (s Stripe) payAmount(amount float32) {

	fmt.Println("Making payment using stripe , the amount is", amount)

}

func (s Razorpay) payAmount(amount float32) {

	fmt.Println("Making payment using stripe , the amount is", amount)

}

/*

NOTE := As we know the data we enter into a struct is optional , so sometimes it is possible that we forgot to initialise the struct , so for better
approach it is better to use the constructor function because if we will be using function we have to provide the  parameter inside it
as it is not optional

*/

func main2() {

	// razorPayGW := Razorpay{};

	gateway := Stripe{} //now here for single time we generate the instance and pass it inside the Payment struct and that will be used everywhere , wherever we are using Payment struct.

	// newPayment := Payment{gateway: razorPayGW} // the moment we defined interface as the type inside the struct this will stop complainning
	newPayment := Payment{gateway}

	newPayment.makePayment(389.34)

	/*
		Now the problem with teh above approach is , like lets suppose if i want to change the payment provider then i have to change everything
		or atleast have to make many changes which is not a good approach as in the struct the data we are taking is of stripe so if we try to
		razorpay anywhere so obviously it will give us error until or unless we change the type of variable we ðefined in the struct.


		So the solution for this problem is interfaces.

	*/

	/*

		Now when we are dealing with interfaced just make sure that whenver a struct is adapting that interface like making sure to follow rules as per that
		interface , the method defined inside the interface should match with the method we are defining upon the struct , like lets suppose if there a
		method in the interface makePayment(amount float32) so this exact method should exist in the method of the struct we are going to pass for satisfying
		the interface exact name with exact params like exact function signature , we will see a clean example below.

	*/

}

//Now here lets see a clean implementation of what we learn above

// First of all we defined a interface which we will pass inside the struct to make it dynamic
type makePaymenter interface {
	// pay(amount float32) (error, bool) //if we want to return something through the function so this is how we define it in the method if there is single item then directly type bool or error if there are multiple items then pass them inside the brackets like i did here.
	pay(amount float32) (error, bool) //now here we pass the method that this method should be there whichever struct trying to implement this interface
}

//Now the payment gateway struct inside which we will say that the type of variable should be of type interface so that we are not hardcoding it but makeing it dynamic as any struct who is implementing the interface which we defined above will be eligible to be passed here.

type PaymentGW struct {
	gateway makePaymenter // pass the interface as the type of variable
}

/*
Now here we have introduced the constructor function, first of all there is no constructor function type of thing in go ,
we usually call this normal function as constructor function to understand things better through which we will initialise our main struct
as it is a good practice to go though this As we know the fields inside a struct are optional so it is better go with function because
function parameters are not optional thats why this is better approach as we may forget to initialise the struct and then when we call a method upon
it , we will get nil pointer error , so this is a better approach.
*/
func NewPaymentGW(gateway makePaymenter) *PaymentGW {

	if gateway == nil {

		panic("please enter valid gateway")

	}

	return &PaymentGW{

		gateway: gateway,
	}

}

// Now here we created a struct which we want to pass inside the PaymentGW struct
type Paypal struct{}

// Now here comes the main thing which is the method of the struct, now here we are telling that we are implementing the interface defined above and this method is attached with the struct we want to pass as variable , so by making a method which implements the interface we are making the struct eligible to gets passed in the make struct, if we dont do this then we will get an error and the struct wont be eligible.
func (p Paypal) pay(amount float32) (error, bool) {

	fmt.Println("Making payment through paypal", amount)
	return nil, true

}

func main() {

	paypalGW := Paypal{} //now here we generated the instance of struct we want to pass as variable

	// newPaymentGW := PaymentGW{gateway: paypalGW} // now finallty here we are passing the instance as variable and we are not getting any error because the struct implements the interface which is the type which variable was expecting.
	newPaymentGW := NewPaymentGW(paypalGW) // here now we are using our constructor function to initialise our main struct which is a good approach.

	newPaymentGW.gateway.pay(34.34) //now calling the method.

	//This was a clean implementation of the stuff which we learnt.

	/*

		Now to put everything as summary

		If we put any struct variable as hardcoded inside the main struct then everytime whenever we would ne wanting to change the service , like lets suppose
		previously we were using paypal but now we want to use razorpay so to change that we have to make a hell lot of changes as we have hardcoded
		the paypal struct type so to escape from this problem , interface comes in to the picture which says that instead of hard coding any struct type
		it would be better to pass the interface as the type which states any struct which has implemented interfaces methods would be eligible to pass
		as the parameter inside the struct where we are expecting the variable type to be of interface type.

		So now instead of making so many changes in our code we can just simply extend our code , like previosuly we were using paypal , so now we just
		have to create a struct for the razorpay then have to implement the methods defined in the interface and thats it now it is eligible to be used
		not like previously where everytime we have to define a new struct and then have to change the type of variable inside the main struct and then
		also have to change method related to it.

		This one clean as the work gets done with least possible changes.

	*/

}
