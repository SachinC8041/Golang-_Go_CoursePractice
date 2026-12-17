package main

import "fmt"

func main() {
	var a, b int = 10, 20
	var result int

	//addition
	result = a + b
	fmt.Println("Addition of a and b is :", result)

	//subtraction
	result = a - b
	fmt.Println("Subtraction of a and b is :", result)

	//multiplication
	result = a * b
	fmt.Println("Multiplication of a and b is :", result)

	//division
	result = b / a
	fmt.Println("Division of b and a is :", result)

	//modulus
	result = b % a
	fmt.Println("Modulus of b and a is :", result)
}
