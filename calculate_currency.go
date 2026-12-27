package main

func CalculateCurrency(index int, value float64) (string, float64) {
	return sortCurrency[index-1], value * listOfCurrency[sortCurrency[index-1]]
}
