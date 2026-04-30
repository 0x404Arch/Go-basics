package main

import "fmt"

func main() {
	// MAIN TYPES
	// string
	// bool
	// int
	// int  int8  int16  int32  int64
	// uint uint8 uint16 uint32 uint64 uintptr
	// byte - alias for uint8
	// rune - alias for int32
	// float32 float64
	// complex64 complex128

	// Using var
	var name string = "Tony" // same as - var name = "Tony"
	fmt.Println("Name is:", name)

	var age int = 17
	fmt.Println("Age is:", age)

	fmt.Println(name, age)

	fmt.Printf("%T\n", name) // Type of name - string
	fmt.Printf("%T\n", age)  // Type of age - int

	age = 14
	fmt.Println("Age is:", age)

	// Using const
	const fruit string = "Mango"
	fmt.Println("My favorite fruit is:", fruit)

	// fruit = "Mango" // cannot assign to fruit (neither addressable nor a map index expression)

	// Shorthand - can only be used within a function
	// name := "Tony"
	// email := "tony@gmail.com"

	name, email := "Tony", "tony@gmail.com"
	fmt.Println(name, age, email)
}
