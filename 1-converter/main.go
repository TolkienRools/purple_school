package main

import (
	"fmt"
)

func read_data() (string, error) {
	var input string
	n, err := fmt.Scan(&input)
	if err != nil || n != 1 {
		return "", err
	}
	return input, nil
}

func convert(
	value string,
	first_currency string,
	second_currency string,
) float64 {
	return 0.0
}

func main() {
	const usd_to_eur float64 = 0.94
	const usd_to_rub float64 = 0.22
	const eur_to_rub float64 = usd_to_eur * usd_to_rub

	input, err := read_data()
	if err != nil {
		fmt.Println(err)
		return
	}

	_ = convert(input, "USD", "EUR")
	_ = convert(input, "USD", "RUB")
	_ = convert(input, "EUR", "RUB")

	fmt.Println(usd_to_eur, input)
	fmt.Println(usd_to_rub, input)
	fmt.Println(eur_to_rub, input)
}
