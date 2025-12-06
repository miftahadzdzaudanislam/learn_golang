package main

import "fmt"

// Nil ada di beberapa tipe data seperti pointer, slice, map, function, interface, dan channel
func newMap(name string) map[string]string {
	if name == "" {
		return nil
	} else {
		return map[string]string{
			"name": name,
		}
	}
}

func main() {
	data := newMap("Miftah Adz Dzaudan")

	if data == nil {
		fmt.Println("Data map kosong")
	} else {
		fmt.Println(data["name"])
	}
}