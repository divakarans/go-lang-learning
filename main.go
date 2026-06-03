package main

import (
	"fmt"
)

func main() {
	num := 5

	if num <= 10 {
		fmt.Println("num is lesser than 10")
	} else if num >= 10 {
		fmt.Println("number is greater that 10")
	} else {
		fmt.Println("number is equal to 5")
	}
}
