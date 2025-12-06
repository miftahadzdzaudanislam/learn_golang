package main

import "fmt"

// fungsi tanpa parameter dan tanpa return value
func sayHello() {
	fmt.Println("Hello")
}

// fungsi dengan parameter dan tanpa return value
func sayHelloTo(firstName string, lastName string) {
	fmt.Println("Hello", firstName, lastName)
}

// fungsi dengan parameter dan return value
func getHelloTo(name string) string {
	hallo := "Hello " + name
	return hallo
}

// fungsi dengan multiple return value
func getFullName() (string, string) {
	return "Miftah", "Adz"
}

// fungsi dengan named return value
func getFullNameNamed() (firstName, middleName, lastName string) {
	firstName = "Miftah"
	middleName = "Adz"
	lastName = "Dzaudan"

	return firstName, middleName, lastName
}

// Variadic function (fungsi dengan parameter variabel)
func sumAll(numbers ...int) int {
	total := 0
	for _, number := range numbers {
		total += number
	}
	return total
}

// function as value
func getGoodBye(name string) string  {
	return "Goodbye " + name
}

// function as parameter
func sayHelloWithFilter(name string, filter func(string) string)  { // tanpa type alias
	nameFiltered := filter(name)
	fmt.Println("Hello", nameFiltered)
}

func spamFiller(name string) string {
	if name == "Anjing" {
		return "..."
	} else {
		return name
	}
}

// Anonymous function (fungsi tanpa nama)
type Blacklist func(string) bool // function type alias
func registerUser(name string, blacklist Blacklist)  {
	if blacklist(name) {
		fmt.Println("You are blacklisted", name)
	} else {
		fmt.Println("Welcome", name)
	}
}

// function faktorial dengan loop
func factorialLoop(value int) int {
	result := 1

	// loop untuk menghitung faktorial
	for i := value; i > 0; i-- {
		result *= i
	}

	return result
}

// recursive function (fungsi yang memanggil dirinya sendiri)
func factorialRecursive(value int) int {
	if value == 0 {
		return 1
	}
	return value * factorialRecursive(value - 1)
}

func main()  {
	sayHello()

	// fungsi dengan parameter
	fmt.Println("-- Fungsi dengan parameter --")
	sayHelloTo("Miftah", "Adz")
	sayHelloTo("Arya", "Sastra")
	
	// fungsi dengan return value
	fmt.Println("-- Fungsi dengan return value --")
	result := getHelloTo("Miftah")
	fmt.Println(result)

	fmt.Println(getHelloTo("Budi"))

	// multiple return value
	fmt.Println("-- Fungsi dengan multiple return value --")
	firstName, lastName := getFullName()
	fmt.Println(firstName, lastName)

	fname, _ := getFullName() // ignore last name
	fmt.Println(fname)

	// named return value
	fmt.Println("-- Fungsi dengan named return value --")
	fName, mName, lName := getFullNameNamed()
	fmt.Println(fName, mName, lName)

	// Variadic function
	fmt.Println("-- Variadic function --")
	total := sumAll(10, 10, 10, 10, 10)
	fmt.Println("Total:", total)

	fmt.Println("Total:", sumAll(10, 10, 10))

	numbers := []int{10, 20, 30, 40, 50}
	fmt.Println("Total Slice:", sumAll(numbers...)) // ubah slice menjadi variadic argument

	// function as value
	fmt.Println("-- Function as value --")
	sayGoodbye := getGoodBye
	fmt.Println(sayGoodbye("Miftah"))
	fmt.Println(sayGoodbye("Budi"))

	// function as parameter
	fmt.Println("-- Function as parameter --")
	sayHelloWithFilter("Miftah", spamFiller)
	sayHelloWithFilter("Anjing", spamFiller)

	// Anonymous function
	fmt.Println("-- Anonymous function --")
	// simpan ke dalam variable
	blacklist := func(name string) bool {
		return name == "Anjing"
	}
	registerUser("Miftah", blacklist)

	// langsung panggil anonymous function
	registerUser("Anjing", func(name string) bool {
		return name == "Anjing"
	})

	// function faktorial dengan loop
	fmt.Println("-- Function faktorial dengan loop --")
	factorial := factorialLoop(10) // 10! = 10 x 9 x 8 x ... x 1
	fmt.Println("Factorial:", factorial)

	// recursive function
	fmt.Println("-- Recursive function --")
	factorial2 := factorialRecursive(10) // 10! = 10 x 9 x 8 x ... x 1
	fmt.Println("Factorial Recursive:", factorial2)
}