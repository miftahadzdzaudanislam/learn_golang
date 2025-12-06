package main

import "fmt"

func main() {
	name := "Miftah"

	switch name {
	case "Miftah":
		fmt.Println("Hello Miftah")
	case "Budi":
		fmt.Println("Hello Budi")
	default:
		fmt.Println("Hello, who are you?")
	}

	// switch short statement
	switch length := len(name); length > 5 {
	case true:
		fmt.Println("Your name is very long")
	case false:
		fmt.Println("Your name is long")
	}

	// switch without condition
	name = "Ufwufwefwefwsadefas"
	length := len(name)
	switch {
	case length > 10:
		fmt.Println("Your name is very long")
	case length > 5:
		fmt.Println("Your name is long")
	default:
		fmt.Println("Your name is short")
	}
}