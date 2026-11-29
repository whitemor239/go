package main

import (
	"fmt"
	"sync"
	"time"
)


func print(i int, wg *sync.WaitGroup){
	fmt.Println("start: ",i)
	time.Sleep(2 * time.Second)
	fmt.Println("end: ", i)
	wg.Done()
}


func plus(a int, b int)int{
	
	return a+b
	
}

func main(){
	fmt.Println(plus(2,3))

	ch:=make(chan int, 3)

	ch<-10
	ch<-100
	ch<-1000

	fmt.Println("len: ",len(ch))
	fmt.Println("cap: ",cap(ch))
	
	fmt.Println(<-ch)

	fmt.Println("len: ",len(ch))
	fmt.Println("cap: ",cap(ch))

	fmt.Println(<-ch)

	fmt.Println("len: ",len(ch))
	fmt.Println("cap: ",cap(ch))
	

	var wg sync.WaitGroup

	number:=3

	for i := 0; i < number; i++ {
		wg.Add(1)
		go print(i, &wg)
	}

	wg.Wait()
}