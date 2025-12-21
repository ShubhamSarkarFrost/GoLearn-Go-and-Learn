package main

import (
	"fmt"
	"os"
)

func writeBalanceToFile(balance float64){
  balanceText := fmt.Sprint(balance)
  os.WriteFile("balance.txt", []byte(balanceText), 0644)
}

var balance float64 = 1000.0 // Initial balance

func main() {
    fmt.Println("Welcome to Go's Bank Mainframe")
    
    for {
        fmt.Println("What do you want to do?")
        fmt.Println("1- check balance")
        fmt.Println("2- deposit money")
        fmt.Println("3- withdraw money")
        fmt.Println("4- exit application")
        
        var choice string
        fmt.Print("Enter choice (1-4): ")
        fmt.Scanln(&choice)
        
        switch choice {
        case "1":
            checkBalance()
        case "2":
            depositMoney()
        case "3":
            withdrawMoney()
        case "4":
            fmt.Println("Thank you for using Go's Bank!")
            return // Exit the program
        default:
            fmt.Println("Invalid choice! Please enter 1, 2, 3, or 4.")
        }
    }
}

func checkBalance(){
	fmt.Printf("Your current balance is: $%.2f\n", balance)
}

func depositMoney(){
	 var amount float64
    fmt.Print("Enter deposit amount: $")
    fmt.Scanln(&amount)
    
    if amount <= 0 {
        fmt.Println("Deposit amount must be positive!")
        return
    }
    
    balance += amount
    fmt.Printf("Deposited $%.2f successfully. New balance: $%.2f\n", amount, balance) 
	writeBalanceToFile(balance)
}

func withdrawMoney() {
    var amount float64
    fmt.Print("Enter withdrawal amount: $")
    fmt.Scanln(&amount)
    
    if amount <= 0 {
        fmt.Println("Withdrawal amount must be positive!")
        return
    }
    
    if amount > balance {
        fmt.Println("Insufficient balance!")
        return
    }
    
    balance -= amount
    fmt.Printf("Withdrew $%.2f successfully. New balance: $%.2f\n", amount, balance)
	writeBalanceToFile(balance)
}