package main

// Importing multiple packages we use. - () and in separate lines
import (
	"fmt"
	"math"
	"go-basics/src/03_packages/utils"
)

func main() {
	fmt.Println(math.Floor(2.7))
	fmt.Println(math.Ceil(2.7))
	fmt.Println(math.Sqrt(64))

	fmt.Println(utils.Reverse("Hello"))
}
