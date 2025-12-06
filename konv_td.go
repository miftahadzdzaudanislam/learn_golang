package main

import "fmt"

func main() {
	// konversi dari int32 ke int64 dan int16
	var nilai32 int32 = 32768
	var nilai64 int64 = int64(nilai32)
	var nilai16 int16 = int16(nilai32) // overflow

	fmt.Println(nilai32)
	fmt.Println(nilai64)
	fmt.Println(nilai16)

	// konversi dari string ke []byte
	name := "Miftah"

	e := name[0]
	eString := string(e)

	fmt.Println(name)
	fmt.Println(e)
	fmt.Println(eString)
}