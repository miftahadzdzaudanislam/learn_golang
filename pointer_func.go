package main

import "fmt"

// Struct Address
type Address struct {
	City, Province, Country string
}

// Function pointer
func ChangeCountryToIndonesia(address *Address)  {
	address.Country = "Indonesia"
}

func main()  {
	address := Address{}
	ChangeCountryToIndonesia(&address)

	fmt.Println(address)
}