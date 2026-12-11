package main

import "fmt"

// Pointers are variables to store memory location rather than values like int ot floats
func main() {
	var p *int32 = new(int32) // states var p holds memory address of an int32. Make sure you do this before assigning a value, you need the pointer to actually be assigned a memory address before adding a value like on line 11 else it would return an error as the address the pointer holds is 'nil'
	var i int32
	fmt.Printf("The value p points to is: %v\n", *p) // using the * symbol in front would de-reference the pointer and return the actual pointer value and not memory location
	fmt.Printf("The value of i is: %v\n", i)
	*p = 10 //change the value at the memory location


	p = &i // refers to the memory address of i. So in short they represent the same value
	*p = 1 // changes the value of i as well
	
	fmt.Printf("The value of is: %v\n", i)

	var k int32 = 2
	i = k // copies k's value into i's memory location
	fmt.Printf("Value of p is: %v\n", *p)

	// The main exception of the copy-paste behavior is using slices
	var slice = []int32{1,2,3}
	var sliceCopy = slice
	sliceCopy[2] = 4
	fmt.Println(slice)
	fmt.Println(sliceCopy)

	// The original slice value changes as well because slices are basically containing pointers to an underlying array so tweaking a value tweaks the value in the underlying array which then tweaks the value in the orignal slice and copied slice



	//
	var thing1 = [5]float64{1,2,3,4,5}
	fmt.Printf("The memory location of thing1 arr is: %p\n", &thing1)
	var result [5]float64 =  square(&thing1)

	fmt.Printf("The result is: %v\n", result)
}

// takes an arr of size 5 and squares all the values
func square(thing2 *[5]float64) [5]float64 {
	fmt.Printf("The memory location of thing2 arr is: %p\n", thing2)
	for i:= range thing2{
		thing2[i] = thing2[i]*thing2[i]
	}
	return *thing2
}

// pointers are useful for passing large params to prevent dumplicating data and more memory usage just know they use the same array so modifying changes the underlying one