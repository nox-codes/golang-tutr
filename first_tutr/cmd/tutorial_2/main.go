package main

import "unicode/utf8"
import "fmt"

func main() {
	var intNum int16 = 22
	fmt.Println(intNum)

	var floatNum float32 = 13.1
	fmt.Println(floatNum)

	var resultFloat float32 = float32(intNum) + floatNum
	fmt.Println("Float result: ", resultFloat)
	
	var resultInt int16 = intNum + int16(floatNum)
	fmt.Println("Int result: ", resultInt)


	// String data types
	var myString string = "Hello  \n World"
	fmt.Println(myString)

	fmt.Println(len("test")) // this isn't the number of characters in the string, its the number of bytes in the string

	// If you wanna find the actual length of a character you use the RuneCountInString function
	fmt.Println(utf8.RuneCountInString("test"))
	// fyi: Rune is also another data type in golang, they serve as alias for int32, they represent a single unicode code point, just think of em like alternative of char in languages like java
	
	var myRune rune = 'a'
	fmt.Println(myRune)

	var myBoolean bool = false
	fmt.Println(myBoolean)

	var myInt3 int
	fmt.Println(myInt3)


	// Variables can be implemented in 3 ways
	var int4 int = 3;
	var int5 = 3
	int6 := 3

	fmt.Println(int4, int5, int6)

	// initialize multiple variables at once too
	var var1, var2 int = 1, 3
	var4, var3 := 1, 3
	var var5, var6 = 1, 3
	fmt.Println(var1, var2, var3, var4, var5, var6)

	// myVar := foo() // this shorthand method works when you have the data type, but assume we use a function that returns a value, people can't really understand the code well except they read the function

	// this is why its encouraged to use long hand so you can add the type and make the code obvious and easier to underatand when it isnt


	// const are alternative to variables but they are fixed so you can't just change em once declared
	// You also have to declare and initialize the variable with constant, which means you create it and add its value immediately/explicitely. 
	// SO it's mainly used with things you want as fixed values that don't need to be changed, i.e pi/π)
	
	const pi = 3.1415;
	fmt.Println(pi)


	// Slices
	// 
	slice_name := []int{1:8}
	fmt.Print(slice_name, "\n")

	// making slice with make function/method
	slice := make([]int, 8, 32)
	fmt.Print(slice, "\n")

	//modifying a slice
	price := []int{3, 2, 12}

	// locating an element in a slice using index
	fmt.Print(price[1], "\n")

	// changing elements of a slice
	price[1] = 34;
	fmt.Print(price, "\n")

	// appending elements to a slice
	slice_name = append(slice_name, 22, 33, 45)
	fmt.Print(slice_name, "\n")

	// appending one slice to another
	slice_name = append(slice_name, price...)
	fmt.Print(slice_name, "\n")

	// changing length of a slice
	slice2 := []int{9, 22, 31, 89, 73}
	slice3 := []int{1:5}
	fmt.Printf("The slice is %v, length is %v, and capacity is %v\n", slice2, len(slice2), cap(slice2))
	fmt.Printf("The second slice is %v, length is %v, and capacity is %v\n", slice3, len(slice3), cap(slice3))

	// change length by re-slicing the array
	slice3 = []int{1:3}
	fmt.Print(slice3, "\n")

	// append length by appending items
	slice3 = append(slice3, 20, 33, 67, 12, 9)
	fmt.Print(slice3, "\n")

	// Memory efficiency using copy
	// copy(dest, src) dest and src being the 2 slices it takes in, Golang copies dest from src to dest
	fmt.Print(slice2, "\n")
	copy(slice3, slice2)
	fmt.Print("\n", slice2, "\n")
}