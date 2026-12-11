package main


import (
	"fmt"
	// "math/rand"
	"time"
	"sync"
)


// Way to launch multiple functions and run concurently, so multiple tasks in progress at the same time

var m = sync.RWMutex{} // mutex is short for mutual exclusion, we have Mutex and RWMutes(read-write mutex, gives use Rlock and RUnlock(Read lock and read unlock))
var wg = sync.WaitGroup{} // initialize a wait group
var dbData = []string{"id1", "id2", "id3", "id4", "id5"}
var results = []string{} // slice to store all results from DB

func main() {
	t0 := time.Now()
	for i:=0; i<len(dbData); i++ {
		wg.Add(1) // add one job to the wait group or to the counter
		go dbCall(i) // go keyword makes function run concurrently
	}
	wg.Wait() // waits till the program is done before running the code below, so once counter is 0 it runs the tasks
	fmt.Printf("Total execution time is: %v\n", time.Since(t0))
	fmt.Printf("The results are %v\n", results)
}

func dbCall(i int) {
	// Simulate a DB call
	var delay float32 =2000
	time.Sleep(time.Duration(delay)*time.Millisecond)
	save(dbData[i])
	log()
	wg.Done() // decrements the wait group job
}

func save(result string) {
	m.Lock()
	results = append(results, result)
	m.Unlock()
}

func log() {
	m.RLock()
	fmt.Printf("The current results are:  %v\n", results)
	m.RUnlock()
}