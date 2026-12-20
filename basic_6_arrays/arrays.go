package main

import "fmt"

func main() {

	//arrays are fixed size , we can not add or remove elements from array
	//default array values are 0 for int , "" for string , false for bool
	var dummyarr [5]int
	fmt.Println("Dummy array is ", dummyarr)

	var dummystrarr [3]string
	fmt.Println("Dummy string array is ", dummystrarr)

	var dummyboolarr [2]bool
	fmt.Println("Dummy bool array is ", dummyboolarr)

	// array initializtion and declaration
	fruits := [4]string{"apple", "banana", "mango", "grapes"}
	fmt.Println("Fruits are ", fruits)
	fmt.Println("Fruit at index 2 is ", fruits[2])

	numbers := [5]int{11, 22, 33, 44, 55}
	fmt.Println("Numbers are ", numbers)

	//traversing an array
	for i := 0; i < len(numbers); i++ {
		fmt.Println("Number at index ", i, " is ", numbers[i])
	}

	for index, value := range fruits {
		fmt.Println("Fruit at index ", index, " is ", value)
	}

	// travesing an array without index with blank identifier / underscore indentifier
	for _, v := range fruits {
		fmt.Println("Fruit name is ", v)
	}

}
