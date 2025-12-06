package main

import "fmt"

func main()  {
	// Singel Konstanta
	const phi = 3.14

	fmt.Println(phi)

	// Multiple Konstanta
	const (
		firstName = "Miftah"
		lastName  = "Adz Dzaudan"
	)
	fmt.Println(firstName, lastName)
}