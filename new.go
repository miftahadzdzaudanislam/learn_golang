package main

import "fmt"

// Struct Address
type Address struct {
	City, Province, Country string
}

func main()  {
	var alamat1 *Address = new(Address)
	var alamat2 *Address = alamat1

	alamat2.Country = "Indonesia"

	fmt.Println(alamat1) // ikut berubah
	fmt.Println(alamat2) // berubah
}