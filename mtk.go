package main

import "fmt"

func main() {
	a := 10
	b := 10
	d := 5
	e := 2
	c := a + b - d*e

	fmt.Println(c)

	// Augmented assignment
	i := 10
	i += 10
	fmt.Println(i)

	i += 5
	fmt.Println(i)

	// Unary operator
	j := 1
	j++ // tambah 1
	fmt.Println(j)
	j++ // tambah 1
	fmt.Println(j)
	j-- // kurang 1
	fmt.Println(j)
}