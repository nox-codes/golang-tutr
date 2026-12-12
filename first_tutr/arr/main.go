package main

import (
	"fmt"
)

func main(){

	// Arrays
	var intArr [3]int32
	
	var intArr2 [3]int32 = [3]int32{1, 35, 223} // another way to initialize an array.
	intArr3 := [3]int32{22, 1034, 226} // another way again(don't blame me, thats the tutorials fault)

	intArr[1] = 231

	fmt.Println(intArr[0])
	fmt.Println(intArr[1:3])
	fmt.Println(intArr2[0:3])
	fmt.Println(intArr3[0:3])

	fmt.Println(&intArr[1]) // for printing memory location of array elements

	// Slices — wrap arrs to give it a more general, powerful, and convenient interface for data sequences
	// In short, it creates a brand new array so it can hold more elements.(it's capacity doubles)
	// Any index that isn't in the length can't be accessed as it will return an index out of range value
	var intSlice []int32 = []int32{5,4,6} //just omit length values, lol
	fmt.Printf("The length is %v with capacity %v \n", len(intSlice), cap(intSlice))
	intSlice = append(intSlice, 7)
	fmt.Printf("The length is %v with capacity %v \n", len(intSlice), cap(intSlice))


	var intSlice2 []int32 = []int32{8,9}
	intSlice2 = append(intSlice2, intSlice...) //spread operator
	fmt.Println(intSlice2)

	var intSlice3 []int32 = make([]int32, 3, 8)
	fmt.Println(intSlice3)


	// Maps
	// 
	// Key—Value pairs

	var myMap map[string]uint8 = make(map[string]uint8) // intialized a map with unsinged int 8bit
	fmt.Println(myMap)

	var myMap2 = map[string]uint8{"Adam": 23, "Jane": 19} // another method to initialize a map
	// fmt.Println(myMap2["Adam"]) 

	// Trying to get the value from a map with a key that's non-existent would return the map's default value for the type. in the earlier case you would get 0. 
	// 
	// Maps also return an optional second value which is a boolean, so you get "true" if the value exists and "false" if it doesn't
	
	var age, ok = myMap2["Adam"]
	fmt.Printf("The age is %v and boolean value is %v\n", age, ok)
	age, ok = myMap2["John"]
	if ok {
		fmt.Printf("The age is %v \n", age)
	}	else {
		fmt.Printf("Invalid Name\n")
	}

	// to delete a value from a map you use the built in delete func
	// delete(myMap2, "Adam") // first argument being map name and second the Key you want to remove

	// Loops/Iteration
	// Maps can be iterated through as well
	// We use the range keyword
	// No order is preserved, so same map could give you different results
	for name, age := range myMap2 {
		fmt.Printf("Name: %v, Age: %v\n", name, age)
	}

	for i, v := range intArr {
		fmt.Printf("Index: %v, Value: %v \n", i, v)
	} 

	var i int = 0
	for {
		if i >= 10 {
			break
		}
			fmt.Println(i)
			i++
	}

	// Another way to do what was done above is this
	for i:=0; i<10; i++ {
		fmt.Println(i)
	} 


	// Shorthand methods you may need later
	// i--
	// i++
	// i+=10 (increments by 10)
	// i-=10 (decrements by 10)
	// i*=10 (multiplies by 10)
	// i/=10 (divides by 10)
}