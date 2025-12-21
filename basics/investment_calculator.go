// package main

// import (
// 	"fmt"
// 	"math"
// )

// func main(){
// 	const inflationRate = 2.5
// 	var investment_amount float64
// 	var years float64
// 	expectedReturnRate := 5.5
    
// 	fmt.Print("Investment Amount:")
// 	fmt.Scan(&investment_amount)

// 	fmt.Print("Expected Return Rate:")
// 	fmt.Scan(&expectedReturnRate)

// 	fmt.Print("Years:")
// 	fmt.Scan(&years)

// 	futureValue := investment_amount * math.Pow(1+expectedReturnRate/100,years)
// 	futureRealValue := futureValue / math.Pow(1+inflationRate/100, years) 
// 	fmt.Println("Future Values Real: %v\nFuture Values (adjusted for inflation): %v",futureValue,futureRealValue)
	// fmt.Println("Future Value:",futureValue)
}