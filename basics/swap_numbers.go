package main

import "fmt"

func swapNumbers(a,b *int){
	*a, *b = *b , *a
}

func main(){
	 x, y := 10, 20
    fmt.Printf("Before: x=%d, y=%d\n", x, y)
    swapNumbers(&x, &y)
    fmt.Printf("After: x=%d, y=%d\n", x, y)
}