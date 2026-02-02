package main

import "fmt"

func main() {

	//Fixed size are arrays and dynamic size are slices , so basically slices are important in go as arrays are important in js.

	var marks [3]int

	marks[0] = 2
	marks[1] = 20
	marks[2] = 200

	fmt.Println(marks)

	numbers := [2]int{900, 232} //this is known as array literal

	fmt.Println(numbers)

	//Now Lets see slices

	names := []string{"yash", "raj", "jain"} // as we can see we havent defined any size so it is dynamic in size this is the major difference between array and slice.

	fmt.Println(names)

	fmt.Println("The last element in the name slice is", names[len(names)-1]) //len property is used to get the length of the slice

	var nums []int //thats how we can only initialise a slice without providing any initial data into it.

	nums = append(nums, 19) //later on can use append property which will help us to initalise the data in the created slice.

	fmt.Println("The appended element is", nums)

	data := make([]int, 0, 5) //so thats how we create a slice with the help of make function , here we are also definning the length and capacity of the slice respectively.

	/*

		So basically what i have understood from the capacity thing is , that if predefined the capacity of a slice it will help us in better memory management
		as the capacity is predefined so the system doesnt have to calculate it by itself , till what i have understood, like if we defined the capacity
		to 3 then it is predefined means whenver we are assigning a value into the slice , the system doesnt have to recalculate the capacity again and
		again as it is already mentioned so thats how our memory will be saved and we will get a boost in the performance

	*/

	fmt.Println(data, len(data), cap(data))

	//Lets see how can we append 2 slices together

	todos := []string{"Working With golang", "learning golang"}
	moreTodos := []string{"learning go in depth"}

	todos = append(todos, moreTodos...) //here as we can see if we want to append a slice into another one we have to use spread operator ... like we use in js else we will get an error.

	fmt.Println("All todos", todos)

	//Now lets see how to loop over slice.

	//In go lang we can use for range to loop over a slice

	views := []int{90, 34, 45, 5645, 4, 54, 546, 565, 65, 65, 65, 5656}

	var viewsTotal int

	for index, value := range views { //in this for range loop , we get 2 values first index second the value

		fmt.Println("For index", index, "value is", value)

		viewsTotal += value

	}

	fmt.Println("The total of views is", viewsTotal)

}
