package main

import "fmt"

// Defer adalah funsi yang akan dieksekusi di akhir function meskipun terjadi error di dalam function
func logging() {
	fmt.Println("Selesai Memanggil Function")
}

func runAplication()  {
	defer logging()
	fmt.Println("Run Aplication")
}

func main() {
	runAplication()
}