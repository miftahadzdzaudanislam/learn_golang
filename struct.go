package main

import "fmt"

// Struct adalah tamplate data / prototipe data
type Customer struct {
	Name, Address string
	Age 		  int
}

// Struct Method / fungsi yang menempel pada struct
func (customer Customer) sayHello(name string)  {
	fmt.Println("Hello", name, "my name is", customer.Name)
}

func main()  {
	var miftah Customer
	miftah.Name = "Miftah Adz Dzaudan"
	miftah.Address = "Indonesia"
	miftah.Age = 20

	fmt.Println(miftah)
	fmt.Println(miftah.Name)
	fmt.Println(miftah.Address)
	fmt.Println(miftah.Age)

	// Struct Literal
	arya := Customer{
		Name: "Arya",
		Address: "Indonesia",
		Age: 21,
	}
	fmt.Println(arya)

	// Struct Literal tanpa nama field
	Budi := Customer{
		"Budi",
		"Indonesia",
		22,
	}
	fmt.Println(Budi)

	// Struct Method
	miftah.sayHello("Arya")
	arya.sayHello("Miftah")
}