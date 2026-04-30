package main

import "fmt"

func Greeting(name string) string {
	return "Hello " + name
}

func Sum(num1 int, num2 int) int {
	return num1 + num2
}

func main() {
	fmt.Println("Hello World")

	fmt.Println(Greeting("Tony"))

	fmt.Println(Sum(4, 5))
}
