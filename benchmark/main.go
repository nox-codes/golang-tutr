package main

import (
	"fmt"
	"time"
)

// Benchamark showing benefits of setting allocation of a Slice ahead of time

func main() {
	var n int = 1000000 // 1million slices
	var testSlice = []int{} // regular empty
	var testSlice2 = make([]int, 0, n) // empty but has a prealloc capacity of 1mill

	fmt.Printf("Total time without preallocation: %v\n", timeLoop(testSlice, n))
	fmt.Printf("Total time with preallocation: %v\n", timeLoop(testSlice2, n))	
}


// takes in slice and number of iteration and then measures how long it takesx
func timeLoop(slice []int, n int) time.Duration {
	var t0 = time.Now()
	for len(slice)<n {
		slice = append(slice, 1)
	}
	return time.Since(t0)
}