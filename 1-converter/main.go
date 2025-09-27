package main

import "fmt"

func main() {
	const usd_to_eur float64 = 0.94
	const usd_to_rub float64 = 0.22

	var eur_to_rub float64 = usd_to_eur * usd_to_rub

	fmt.Println(eur_to_rub)
}
