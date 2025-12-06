package main

import "fmt"

// Type Assertion adalah cara untuk mengkonversi tipe data dari tipe data any ke tipe data spesifik
func random() any {
	// return 10
	return "OK"
}

func main()  {
	result := random()
	fmt.Println(result)

	// resultString := result.(string) // type assertion dari any ke string
	// fmt.Println(resultString)

	// resultInt := result.(int) // type assertion dari any ke int, akan error karena value bukan int
	// fmt.Println(resultInt)

	switch value := result.(type) {
	case string: 
		fmt.Println("String", value)
	case int:
		fmt.Println("Integer", value)
	default:
		fmt.Println("Unknown Type", value)
	}
}