package main

import (
	"fmt"
	"time"
)

// Currency December 2026
var listOfCurrency = map[string]float64{
	"RUB": 81.99,  // US Dollar
	"EUR": 0.93,   // Euro
	"CNY": 6.69,   // Chinese Yuan
	"GBP": 0.78,   // British Pound Sterling
	"CHF": 0.87,   // Swiss Franc
	"AED": 3.67,   // UAE Dirham
	"BYN": 3.01,   // Belarusian Ruble
	"TRY": 51.61,  // Turkish Lira
	"KZT": 455.74, // Kazakhstani Tenge
	"JPY": 161.94, // Japanese Yen
}

var sortCurrency = []string{
	"RUB", // US Dollar
	"EUR", // Euro
	"CNY", // Chinese Yuan
	"GBP", // British Pound Sterling
	"CHF", // Swiss Franc
	"AED", // UAE Dirham
	"BYN", // Belarusian Ruble
	"TRY", // Turkish Lira
	"KZT", // Kazakhstani Tenge
	"JPY", // Japanese Yen
}

func GetAllCurrency() {
	for i, cur := range sortCurrency {
		fmt.Printf("%d. %s\n", i+1, cur)
		time.Sleep(50 * time.Millisecond)
	}
	fmt.Println()
}
