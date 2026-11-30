package main

import "fmt"

func print(){
	fmt.Println("tyler")
}

func value(a int){
	fmt.Println(a)
}

func main(){
	defer func(){
		fmt.Println("amin")
	}()
	a:=1
	defer value(a)
	a=10
	fmt.Println(a)
	fmt.Println("hellow")
}