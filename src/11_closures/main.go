package main

import "fmt"

// Go can support anonymous functions which can form closures
// we can define a function inline without having to name it
func adder() func(int) int {
	sum := 0

	return func(x int) int {
		sum += x
		return sum
	}
}

func main() {
	sum := adder()
	for i := range 10 {
		fmt.Println(sum(i))
	}
}
