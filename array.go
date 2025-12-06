package main

import "fmt"

func main() {
	var names [3]string // 3 adalah ukuran dari array / jumlah elemen array

	names[0] = "Miftah"
	names[1] = "Fauzi"
	names[2] = "Hidayat"

	fmt.Println(names[0])
	fmt.Println(names[1])
	fmt.Println(names[2])
	fmt.Println(names)

	// atau bisa juga seperti ini
	values := [3]int{10, 20}
	
	fmt.Println(values[0])
	fmt.Println(values[1])
	fmt.Println(values[2])

	// array dengan ukuran otomatis
	var fruits = [...]string{
		"Apple", 
		"Banana", 
		"Cherry", 
		"Grape", 
		"Papaya",
	}

	fmt.Println(fruits)
	fmt.Println(len(fruits)) // untuk mengetahui panjang array
	
	// *data array tidak bisa dihapus
}