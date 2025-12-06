package helper

import "fmt"

var version = "1.0.0"           // tidak bisa diakses package lain (huruf depan kecil)
var Aplication = "Golang Dasar" // bisa diakses package lain (huruf depan besar)

// bisa diakses package lain
func SayHello(name string) string {
	return "Hello " + name
}

// tidak bisa diakses package lain
func sayGoodBye(name string) string {
	return "GoodBye " + name
}

// variable dan func bisa diakses di package sendiri
func Contoh() {
	sayGoodBye("Miftah")
	fmt.Println(version)
}