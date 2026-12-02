package main

import (
	"errors"
	"fmt"
	"math"
)



func circleArea(radius float64)(float64, error){
	if radius < 0{
		return 0,errors.New("radius cant be less than zero")
	}
	return math.Pi * radius * radius, nil
}

func main(){

	radius := 20
	area, err := circleArea(float64(radius))
	if err != nil{
		fmt.Println(err)
		return
	}
	fmt.Printf("area of the circle is %0.2f",area)


}