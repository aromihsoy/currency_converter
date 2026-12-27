package main

import (
	"fmt"
	"strconv"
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
			var index int

			for {
				var inputUsd string
				fmt.Print("Enter the amount in USD: ")
				fmt.Scan(&inputUsd)
				fmt.Println()

				var err error

				usd, err = strconv.ParseFloat(inputUsd, 64)
				if err != nil {
					fmt.Println("\033[31mError: Invalid input, please enter a number\033[0m\n")
					continue
				}

				if usd <= 0 {
					fmt.Println("\033[31mError: The value must be greater than 0!\033[0m\n")
					continue
				}
				break
			}

			for {
				var inputIndex string
				fmt.Println("Select the currency number for conversion from the list above:")
				fmt.Scan(&inputIndex)
				fmt.Println()

				var err error

				index, err = strconv.Atoi(inputIndex)
				if err != nil {
					fmt.Println("\033[31mError: Invalid input, please enter a number\033[0m\n")
					continue
				}

				if index <= 0 || index > len(listOfCurrency) {
					fmt.Println("\033[31mError: Currency not found\033[0m\n")
					continue
				}
				break
			}
			currancy_name, result := CalculateCurrency(index, usd)

			fmt.Printf("\033[32mSuccessfully:\n USD -> %s\n%.2f = %.2f\033[0m\n\n", currancy_name, usd, result)

		case "exit":
			return

		default:
			fmt.Println("\033[31mError: Invalid command! Try again\033[0m\n")
		}
	}
}
