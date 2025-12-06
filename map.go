package main

import "fmt"

func main() {
	person := map[string]string{
		"name":    "Miftah",
		"address": "Indonesia",
	}

	fmt.Println(person["name"])
	fmt.Println(person["address"])
	fmt.Println(person)

	// make map
	book := make(map[string]string)
	book["title"] = "Belajar Golang"
	book["author"] = "Miftah Adz Dzaudan"
	book["ups"] = "Salah"

	fmt.Println(book)

	// delete map
	delete(book, "ups")
	fmt.Println(book)
}