package main

import "fmt"

func main() {
	var marks int = 90
	var temperature float32 = 36.6
	var name string = "Sachin"
	fmt.Println("Marks:", marks)
	fmt.Println("Temperature:", temperature)
	fmt.Println("Name:", name)
	var age int
	age = 12
	age = 32
	fmt.Println("Age:", age)
	temperature2 := 23.234
	fmt.Println("Temperature2 :", temperature2)
	temperature2 = 34.234
	fmt.Println("Temperature2 :", temperature2)

	//

	//Constants in Go
	const PI float32 = 3.14
	fmt.Println("Value of pi:", PI)

	const (
		Monday    = 1
		Tuesday   = 2
		Wednesday = 3
		Thursday  = 4
		Friday    = 5
		Saturday  = 6
		Sunday    = 7
	)
	//PI = 3.1415 // This will throw an error because PI is a constant and cannot be reassigned
	//fmt.Println("Value of pi:", PI)

}
