package main

import ("fmt"; "errors")

func main() {
	printValue := "Hello World!"
	printMe(printValue)

	var numerator int = 11
	var denominator int = 3
	var result, remainder, err = intDivision(numerator, denominator)
	// One method if...else
	if err != nil {
		fmt.Println(err.Error())
	}else if remainder == 0 {
		fmt.Printf("The result of the integer division is %v\n", result)
	}else {
		fmt.Printf("The result of the integer division is %v with %v \n", result, remainder)
	}
	// Another method switch...case
	// Also Golang breaks out of switch cases by default, so no need to explicitly write em out
	//  switch {
	// 		case err!=nil:
	// 			fmt.Printf(err.Error())
	// 		case remainder==0:
	// 			fmt.Printf("The result of the integer is %v", result)
	// 		default:
	// 			fmt.Printf(("The result of the integer division is %v with %v", result, remainder))
	// }

	// Conditional switch statements. 
	// Suppose we want to print additional values to the console depending on the value of the remainder. This is acheived by inserting the return variable you want to add a condition to

	switch remainder {
		case 0:
			fmt.Printf("The divisio was exact\n")
		case 1, 2:
			fmt.Printf("The divisio was close\n")
		default: 
			fmt.Print("The division was not close\n")
	}

	// %v is for Value
	fmt.Printf("The result of the integer division is %v with remainder %v \n" , result, remainder)
}


//nb: staring curly braces must be on the same line as the defined function
func printMe(printValue string) {
	fmt.Println(printValue)
}


// function arguments are done like this
// func function(argument (data type: int, string, float)) 
func intDivision(numerator int, denominator int) (int, int, error) {
	var err error
	if denominator==0 {
		err = errors.New("Cannot divide by Zero")
		return 0, 0, err
	}
	var result int = numerator / denominator
	var remainder = numerator%denominator
	return result, remainder, err
}