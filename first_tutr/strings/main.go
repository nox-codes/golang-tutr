package main


// String and how they relate to Runes and Bytes
import (
	"fmt"
	"strings"
)

func main() {
	var myString = "résumé"
	var indexed = myString[0] // returns a number?
	fmt.Printf("%v %T\n", indexed, indexed) // printing out the type and value. gives unsigned int??
	for i, v := range myString { // gives us index but skips 2 and still gives numbers??
		fmt.Println(i, v)
	}

	// Strings in GO is basically behaves like an array of bytes
	// Thats why the length returns the number of bytes and not number of chars in the string
	fmt.Printf("Length of %v is %v\n", myString, len(myString))

	// An easier way to deal with iterating through strings is to cast it into an array of runes rather than dealing with the underlying byte aray
	// 
	// Runes are unicode point numbers that represent the chars
	var myString2 = []rune("résumé")
	fmt.Printf("%v\n", myString2)

	// rune types can be declared using a single quote
	var myRune = 'a' 
	fmt.Printf("myRune = %v\n", myRune)

	/*
		Go represents strings with utf-8, ASCII was the earliest method and it used 7bits but it seems GO used utf-8
		with more bits  so they can add more chars like emojis and mandarin chars. utf-32 would have been a suitable
		method but it used a lot of memory and wasted extra bits. UTF-8 allows variable lenght encoding so appropriate
		number of bytes for the character
	
		Uses a predefined encoding pattern
		A character uses 1byte if it starts from 0, 2 if it starts with 110. so ASCII chars all start with 0


		So for the é character earlier it is number 233 but in binary is 11101001, the number therefore needs to be padded so it can be represented in what GO would understand


		Chars using 2 bits which go from 128-2047 are represented as: 110xxxxx 10xxxxxx

		So the é character is represnted as 11101001 would need to be padded with so it can be fit into the UTF-8 encoded representation
	
	 	making it  00011101001 and the representation would be:

			11000011 10101001


		So in the earlier code snippet the reson index 2 is skipped is because the é character in GO uses 2 bits which means when the range key helps use iterate and decode it ends up with 2 bits seperated by a comma but since they're the same they take index 1 and 2 which means index 2 is skipped and then index 3 is whats used left.
	 */




	// String Building
	// We can concatenate strings using the '+' symbol
	var strSlice = []string{"s", "u", "b", "c", "r", "i", "b", "e"}
	var catStr = ""

	for i:= range strSlice {
		catStr += strSlice[i]
	}

	fmt.Printf("\n%v", catStr)

	// the strings are immutable tho so once created they can't be modified. so when we concatenate a string we're creating a new string variable which is inefficient 
	// 
	// So we import GO's String package and create a string builder
	// internally allocated array and rhe values are appended
	var strBuilder strings.Builder
	for i := range strSlice {
		strBuilder.WriteString(strSlice[i]) // values appended into the array here
	}
	catStr = strBuilder.String() // New string created finally
	fmt.Printf("\n%v", catStr)
	

}