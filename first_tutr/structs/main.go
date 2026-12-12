package main

import (
	"fmt"
)

// basically a struct is just like defining your own type
// They can hold mixed types in the form of fields
type gasEngine struct{
	mpg uint8
	gallons uint8
	// ownerInfo owner
} // type {NameOfType} struct{}

type electricEngine struct {
	mpkwh uint8
	kwh uint8
}


/*
 * 
	type owner struct {
		name string
	}
 * 
 */

// method that calculates miles left on a gasEngine 
// Methods are similar to funcs but (e structName) is the difference? so we basically sign the func to the gas engine type

func (e gasEngine) milesLeft() uint8 {
	return e.gallons * e.mpg
}

func (e electricEngine) milesLeft() uint8 {
	return e.kwh * e.mpkwh
}


// Defining and interface
// The interface is helping us make sure that any engine can work as long as it has a milesLeft mehod
type engine interface {
	milesLeft() uint8
}

func canMakeIt(e engine, miles uint8) {
	if miles <= e.milesLeft() {
		fmt.Println("You can make it there!")
	}	else {
		fmt.Println("Need to fuel up first!")
	}
}

// Structs and Interfaces
func  main() {
	// var myEngine gasEngine = gasEngine{mpg: 25, gallons: 15} // how to set structs
	var myEngine gasEngine = gasEngine{25, 15} //owner{"Alex"}(if I added owner) // Field names could also be omitted but must be in order
	// myEngine.mpg = 20 // Can also just be outright written like this

	/*
	 * 
		var myEngine2 = struct { // anonymous struct(not reusable), in short you define and initialize in the same place
			mpg uint8
			gallons uint8
		}{25, 15}
	 * 
	 */

	
	// fmt.Println(myEngine.mpg, myEngine.gallons)

	canMakeIt(myEngine, 50)
}