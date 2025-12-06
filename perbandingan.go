package main

import "fmt"

func main() {
	name1 := "Miftah"
	name2 := "Miftah"

	fmt.Println(name1 == name2) // true
	fmt.Println(name1 != name2) // false

	// Alphabet lebih besar dari ASCII atau numerik
	huruf1 := 'A'
	huruf2 := 'B'

	fmt.Println(huruf1 > huruf2)
	fmt.Println(huruf1 < huruf2)

	// perbadingan boolean
	nilaiAkhir := 90
	absensi := 80

	lulusNilaiAkhir := nilaiAkhir > 80
	lulusAbsensi := absensi > 80

	lulus := lulusNilaiAkhir && lulusAbsensi

	fmt.Println(lulus)
}