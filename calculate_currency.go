package main

func CalculateCurrency(index int, value float64) float64 {
	return value * listOfCurrency[sortCurrency[index-1]]
}
