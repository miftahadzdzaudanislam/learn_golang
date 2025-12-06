package main

import "fmt"

func main() {
	// Closure adalah fungsi yang berinteraksi dengan data-data di dalam scope yang sama
	conter := 0

	// kode program di sini

	increment := func() {
		fmt.Println("Increment")
		conter++
	}

	// *Hati-hati menggunakan closure
	increment()
	increment()
	increment()

	fmt.Println("Counter sekarang =", conter)
}