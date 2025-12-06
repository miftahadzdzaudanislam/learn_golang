package main

import (
	"dasar-go/helper"
	"fmt"
)

func main() {
	result := helper.SayHello("Miftah")
	fmt.Println(result)

	// Access Modifier
	fmt.Println(helper.Aplication) // dari package helper
	helper.Contoh() // berisi variabel dan func dari helper
	
	// Tidak bisa diakses karena huruf depan kecil
	// fmt.Println(helper.version)
	// fmt.Println(helper.sayGoodbye("Miftah"))
}