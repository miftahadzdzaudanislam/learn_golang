package main

import "fmt"

func main() {
	name := "Miftah"

	if name == "Miftah" {
		fmt.Println("Hello Miftah")
	} else if name == "Budi" {
		fmt.Println("Hello Budi")
	} else {
		fmt.Println("Hello, who are you?")
	}

	// if short statement
	if length := len(name); length > 5 {
		fmt.Println("Your name is long")
	} else {
		fmt.Println("Your name is short")
	}
}