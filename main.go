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

			for {
				var input_usd string
				fmt.Print("Enter the amount in USD: ")
				fmt.Scan(&input_usd)
				fmt.Println()

				usd, err := strconv.ParseFloat(input_usd, 64)
				if err != nil {
					fmt.Println("\033[31mError: Invalid input, please enter a number\033[0m\n")
					continue
				}

				if usd <= 0 {
					fmt.Println("\033[31mError: The value must be greater than 0!\033[0m\n")
					continue
				}

				var input_index string
				fmt.Println("Select the currency number for conversion from the list above:")
				fmt.Scan(&input_index)
				fmt.Println()

				index, err := strconv.Atoi(input_index)
				if err != nil {
					fmt.Println("\033[31mError: Invalid input, please enter a number\033[0m\n")
					continue
				}

				if index <= 0 || index > len(listOfCurrency) {
					fmt.Println("\033[31mError: Currency not found\033[0m\n")
					continue
				}

				currancy_name, result := CalculateCurrency(index, usd)

				fmt.Printf("\033[32mSuccessfully:\n USD -> %s\n%.2f = %.2f\033[0m\n\n", currancy_name, usd, result)
				break
			}

		case "exit":
			return
		}
	}
}
