package main

import "fmt"

func main() {
	type NoKTP string

	var ktpMiftah NoKTP = "111111111"
	fmt.Println(ktpMiftah)
	fmt.Println(NoKTP("2222222"))
}