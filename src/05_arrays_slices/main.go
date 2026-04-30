package main

import "fmt"

func main() {
	// Arrays - fixed type
	var fruits [2]string

	// Assign value
	fruits[0] = "Apple"
	fruits[1] = "Mango"
	fmt.Println(fruits)

	// Initialising arrays at the time of declaration
	cars := [2]string{"BMW", "Audi"}
	fmt.Println(cars)

	// Slices - A type of array but it doesn't have a fixed type
	fruitSlice := []string{"Grape", "Banana", "Orange", "Cherry"}
	fmt.Println(fruitSlice)
	fmt.Println(fruitSlice[1:3])
	fmt.Println(len(fruitSlice))
}
