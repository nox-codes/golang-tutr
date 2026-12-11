package main

import (
  "fmt"
  "time"
  "math/rand"
)

var MAX_CHICKEN_PRICE float32 = 5
var MAX_TOFU_PRICE float32 = 3

func main() {
	var chickenChannel = make(chan string)
	var tofuChannel = make(chan string)
	var websites = []string{"walmart.com", "costco.com", "wholefoods.com"}
	for i:= range websites {
		go checkChickenPrices(websites[i], chickenChannel)
		go checkTofuPrices(websites[i], tofuChannel)
	}
	sendMessage(chickenChannel, tofuChannel)
}

func checkChickenPrices(website string, chickenChannel chan string) {
	for {
		time.Sleep(time.Second*1)
		var chickenPrice = rand.Float32()*20
		if chickenPrice<=MAX_CHICKEN_PRICE{
			chickenChannel <- website
			break
		}
	}
}

func checkTofuPrices(website string, c chan string) {
	for {
		time.Sleep(time.Second*1)
		var chickenPrice = rand.Float32()*20
		if chickenPrice<=MAX_TOFU_PRICE{
			c <- website
			break
		}
	}
}

func sendMessage(chickenChannel chan string, tofuChannel chan string) {
	select {
		case website := <-chickenChannel:
			fmt.Printf("Text Sent: Found deal on chicken at %v.\n", website)
		case website:= <-tofuChannel:
			fmt.Printf("Email Sent: Found deal on tofu at %v.\n", website)
	}
}

// Enable go routines to pass around info
// 
// Hold data, Thread safe, Listen for Data
// func main() {
// 	var c = make(chan int, 5)
// 	go process(c) // start go routine
// 	for i:= range c {
// 		fmt.Println(i) // waits for value to be set in channel then prints
// 		time.Sleep(time.Second*1)
// 	}
// }

// func process(c chan int) {
// 	for i:=0; i<5; i++ {
// 		c<-i
// 	}
// 	fmt.Println("Exiting program")
// 	close(c) // notifies any process using the channel that the channel is done
// 	// c <- 123 // sets the value
// }