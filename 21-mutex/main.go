package main

import (
	"fmt"
	"sync"
)
var x=0
func sum(wg *sync.WaitGroup,m *sync.Mutex){
	m.Lock()
	x++
	m.Unlock()
	wg.Done()
}

func main(){
	var w sync.WaitGroup
	var m sync.Mutex
	for i := 0; i < 100000000; i++ {
		w.Add(1)
		go sum(&w, &m)
	}

	w.Wait()
	fmt.Println("final: ",x)
}