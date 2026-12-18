package main

import "fmt"

func main() {
	var a int = 5

	for i := 1; i <= 10; i++ {
		fmt.Println(i * a)
	}

	//using for loop for start pattern
	for i := 1; i <= 5; i++ {
		for j := 1; j <= i; j++ {
			fmt.Printf("* ")
		}
		fmt.Println()
	}

	fmt.Println("--------------------------------")

	//iterate over collection
	numbers := []int{11, 22, 33, 44, 55, 66}
	for index, value := range numbers {
		fmt.Printf("Index: %d, Value :%d \n", index, value)
	}
	fmt.Println()

	//break and continue statements
	for i := 1; i <= 20; i++ {

		if i == 10 || i == 12 {
			continue
		}

		if i == 18 {
			break
		}
		if i%2 == 0 {
			fmt.Println("Even number is ", i)
		}
	}

	for i := range 12 {
		fmt.Println(i * i)
	}
<<<<<<< HEAD

	// there is no while loop in golang but we can use for loop as while loop
	var guessNumber int = 100
	for guessNumber < 200 {
		if guessNumber%5 == 0 && guessNumber%4 == 0 {
			fmt.Println("Guess Number is divisible by 5 and 4 is ", guessNumber)
		}
		guessNumber += 2
	}
=======
>>>>>>> 3b97937df57cd1e3c57068f15f486653ea464c85
}
