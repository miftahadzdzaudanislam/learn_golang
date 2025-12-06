package main

import "fmt"

// Interface adalah tipe data abstrak yang berisi kumpulan method
type HasName interface {
	GetName() string
}

// Struct Person yang mengimplementasi interface HasName
type Person struct {
	Name string
}

func (person Person) GetName() string {
	return person.Name
}

// Struct Animal yang mengimplementasi interface HasName
type Animal struct {
	Name string
}

func (animal Animal) GetName() string {
	return animal.Name
}

// Function SayHello yang menerima parameter bertipe HasName
func SayHello(value HasName)  {
	fmt.Println("Hello", value.GetName())
}

func main()  {
	miftah := Person{Name: "Miftah Adz Dzaudan"}
	SayHello(miftah)

	kucing := Animal{Name: "Kiro"}
	SayHello(kucing)
}