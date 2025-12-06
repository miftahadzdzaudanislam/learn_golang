package main

import "fmt"

func main()  {
	// Variabel dengan Var Tanpa Inisialisasi
	var name string

	name = "Miftah"
	fmt.Println(name)

	// Variabel dengan Inisialisasi
	var friendName = "Arya"
	fmt.Println(friendName)

	var age = 20
	fmt.Println(age)

	// Cara Cepat deklarasi variabel
	// *Hanya untuk deklarasi awal
	country := "Indonesia"
	fmt.Println(country)

	country = "Jepang"
	fmt.Println(country)

	// Multiple Variabel
	var (
		firstName = "Miftah"
		lastName  = "Adz Dzaudan"
	)
	fmt.Println(firstName, lastName)
}