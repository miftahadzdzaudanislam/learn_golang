package main

import (
	"dasar-go/database"
	_ "dasar-go/internal" // blank identifier
	"fmt"
)

func main() {
	fmt.Println(database.GetDatabase())
}