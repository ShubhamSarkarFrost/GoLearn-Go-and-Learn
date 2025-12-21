package main

import (
	"fmt"
	"math"
	"strconv"
)

func is_armstrong(num int) bool {
	numStr := strconv.Itoa(num)
    length := len(numStr)
    sum := 0

	for _, digitChar := range numStr {
		digit := int(digitChar - '0')
		 sum += int(math.Pow(float64(digit), float64(length))) 
	}

	return sum == num
}

func main(){
  var number int
    fmt.Print("Enter a number: ")
    fmt.Scanln(&number)
    
    if is_armstrong(number) {
        fmt.Printf("%d is an Armstrong number.\n", number)
    } else {
        fmt.Printf("%d is not an Armstrong number.\n", number)
    }
}