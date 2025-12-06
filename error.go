package main

import (
	"errors"
	"fmt"
)

func Pembagian(nilai, pembagi int) (int, error) {
	if pembagi == 0 {
		return 0, errors.New("Pembagian dengan NOL")
	} else {
		return nilai / pembagi, nil
	}
}

// =======================================================
// Custom Error
type validationError struct {
	Message string
}

// Method error
func (v *validationError) Error() string {
	return v.Message
}

type notFoundError struct {
	Message string
}

// Method Error
func (n *notFoundError) Error() string {
	return n.Message
}

// Fungsi error
func SaveData(id string, data any) error {
	if id == "" {
		return &validationError{"Validation Error"}
	}

	if id != "Miftah" {
		return &notFoundError{"Data Not Found"}
	}

	// Jika tidak ada error / ok
	return nil
}

func main() {
	hasil, err := Pembagian(100, 0)
	if err == nil {
		fmt.Println("Hasil", hasil)
	} else {
		fmt.Println("Error", err.Error())
	}

	// ===========================================
	// Custom error
	fmt.Println("\n============== Custom Error ===============")
	
	// error1 := SaveData("", nil)
	// error1 := SaveData("arya", nil)
	error1 := SaveData("Miftah", nil)
	if error1 != nil {
		// Terjadi Error
		// if validationErr, ok := error1.(*validationError); ok {
		// 	fmt.Println("Validation error:", validationErr.Error())
		// } else if notFoundErr, ok := error1.(*notFoundError); ok {
		// 	fmt.Println("Not found error:", notFoundErr.Error())
		// } else {
		// 	fmt.Println("Unknown Error:", error1.Error())
		// }

		// Switch Terjadi error
		switch finalError := error1.(type) {
		case *validationError:
			fmt.Println("Validation error:", finalError.Error())
		case *notFoundError:
			fmt.Println("Validation error:", finalError.Error())
		default:
			fmt.Println("Unknown Error:", finalError.Error())
		}
	} else {
		// Sukses
		fmt.Println("Sukses")
	}
}