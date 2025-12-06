package main

import "fmt"

func main() {
	names := [...]string{
		"Miftah", "Adz", "Dzaudan", "Fauzi", "Hidayat", "Azzam",
	}

	slice1 := names[4:6] // dari index 4 sampai 6 (6 tidak termasuk)
	fmt.Println(slice1)

	slice2 := names[:3] // dari index 0 sampai 3 (3 tidak termasuk)
	fmt.Println(slice2)

	slice3 := names[3:] // dari index 3 sampai akhir
	fmt.Println(slice3)

	slice4 := names[:] // dari index 0 sampai akhir
	fmt.Println(slice4)

	// modifikasi data slice
	days := [...]string{"Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"}
	
	daySlice1 := days[5:] // Sabtu dan Minggu
	fmt.Println(daySlice1)

	daySlice1[0] = "Sabtu Baru" // mengubah data slice
	daySlice1[1] = "Minggu Baru" // mengubah data slice
	fmt.Println(daySlice1)	
	fmt.Println(days)

	daySlice2 := append(daySlice1, "Libur Baru") // menambah data slice
	daySlice2[0] = "Sabtu Lama" // mengubah data slice
	fmt.Println(daySlice1)
	fmt.Println(daySlice2) 
	fmt.Println(days)

	// make slice
	newSlice := make([]string, 2, 5) // len = 2, cap = 5
	newSlice[0] = "Miftah"
	newSlice[1] = "Fauzi"

	fmt.Println(newSlice)
	fmt.Println(len(newSlice)) // untuk mengetahui panjang slice
	fmt.Println(cap(newSlice)) // untuk mengetahui kapasitas slice

	newSlice2 := append(newSlice, "Hidayat") // menambah data slice
	fmt.Println(newSlice2)
	fmt.Println(len(newSlice2))
	fmt.Println(cap(newSlice2))

	newSlice2[0] = "Miftah Baru" // mengubah data slice
	fmt.Println(newSlice)
	fmt.Println(newSlice2)

	// copy slice
	fromSlice := days[:]
	toSlice := make([]string, len(fromSlice), cap(fromSlice))

	copy(toSlice, fromSlice) // copy data dari fromSlice ke toSlice
	fmt.Println(fromSlice)
	fmt.Println(toSlice)

	// Perbedaan array dan slice
	iniArray := [...]int{1, 2, 3} // array
	iniSlice := []int{1, 2, 3}    // slice

	fmt.Println(iniArray)
	fmt.Println(iniSlice)
	
	// *rata rata aplikasi menggunakan slice karena lebih fleksibel
}