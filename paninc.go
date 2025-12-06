package main

import "fmt"

/*
- Panic adalah fungsi untuk menghentikan program secara tiba-tiba ketika terjadi error
- Recover adalah fungsi untuk menangkap panic agar program tetap berjalan
*/

func endApp() {
	fmt.Println("End App")
	message := recover()
	if message != nil {
		fmt.Println("Terjadi Error", message)
	}
}

func runApp(error bool)  {
	defer endApp()
	if error {
		panic("Ups Error")
	}
}

func main() {
	runApp(false)
	runApp(true)
	fmt.Println("Miftah Adz Dzaudan")
}