package main

import "fmt"

// Struct Man
type Man struct {
	Name string
}

// method pointer
func (man *Man) Married() {
	man.Name = "Mr. " + man.Name
}

func main() {
	miftah := Man{"Miftah"}
	miftah.Married()

	fmt.Println(miftah.Name)
}