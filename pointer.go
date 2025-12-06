package main

import "fmt"

// Struct Address
type Address struct {
	City, Province, Country string
}

func main() {
	// Tanpa pointer maka data di copy tidak reference
	address1 := Address{"Subang", "Jawa Barat", "Indonesia"}
	address2 := address1 // copy value

	address2.City = "Bandung"

	fmt.Println(address1) // tidak berubah
	fmt.Println(address2) // berubah
	
	fmt.Println("\n======== Pointer =======")

	// Pointer menjadikan data2 reference ke data1
	address3 := &address1 // pointer

	address3.City = "Bogor"

	fmt.Println(address1) // ikut berubah
	fmt.Println(address2)
	fmt.Println(address3) // berubah

	// Asterisk Operator
	fmt.Println("\n======== Asterisk Pointer =======")
	address3 = &Address{"Jakarta", "DKI Jakarta", "Indonesia"}

	fmt.Println(address1) // tidak berubah
	fmt.Println(address2)
	fmt.Println(address3) // berubah

	fmt.Println("\n======== Asterisk Pointer * Operator =======")
	address4 := &address1 // pointer
	*address4 = Address{"Jakarta", "DKI Jakarta", "Indonesia"}

	fmt.Println(address1) // ikut berubah
	fmt.Println(address2)
	fmt.Println(address3)
	fmt.Println(address4) // berubah
}