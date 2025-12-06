package main

import "fmt"

func main() {
	counter := 1

	for counter <= 10 {
		fmt.Println("Perulangan ke", counter)
		counter++
	}

	fmt.Println("Selesai")

	// for with statement
	for count := 1; count <= 10; count++ {
		fmt.Println("Perulangan ke", count)
	}

	fmt.Println("Selesai")

	// for manual
	names := []string{"Miftah", "Budi", "Joko", "Susi"}
	for i := 0; i < len(names); i++ {
		fmt.Println("Nama ke", i + 1, "adalah", names[i])
	}

	// for range
	for index, name := range names {
		fmt.Println("Index ke", index, "adalah", name)
	}

	// for range without index
	for _, name := range names {
		fmt.Println("Nama", name)
	}
}