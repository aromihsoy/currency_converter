package main

import (
	"fmt"
	"strings"
	"time"
)

func main() {
	fmt.Println("Welcome, this is a currency converter!\n")
	time.Sleep(100 * time.Millisecond)

	for {
		fmt.Println("Please select an action: Convert, Exit")

		var action string
		fmt.Scan(&action)
		action = strings.ToLower(action)
		fmt.Println()

		switch action {
		case "convert":
			fmt.Println("Here is the list of currencies available for conversion:")

			GetAllCurrency() //Prints a list of currencies

			var usd float64
			fmt.Print("Enter the amount in USD: ")
			fmt.Scan(&usd)
			fmt.Println()

			var index int
			fmt.Println("Select the currency number for conversion from the list above:")
			fmt.Scan(&index)
			fmt.Println()

			fmt.Printf("Successfully:\n %.2f = %.2f\n\n", usd, CalculateCurrency(index, usd))

		case "exit":
			return
		}
	}
}
