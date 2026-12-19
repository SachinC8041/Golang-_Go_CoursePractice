package main

import "fmt"

func main() {
	var num_1, num_2 int = 12, 11
	var boolfirst bool = true

	// ! is not , || is or , && is and
	fmt.Println(!boolfirst)
	fmt.Println((num_1 > num_2) && (num_1 != num_2))
	fmt.Println((num_1 > num_2) || (num_1 != num_2))

	// == is equal to , != is not equal to , > is greater than , < is less than , >= is greater than equal to , <= is less thanor equal to
	fmt.Println(num_1 == num_2)
	fmt.Println(num_1 != num_2)
	fmt.Println(num_1 > num_2)
	fmt.Println(num_1 < num_2)
	fmt.Println(num_1 >= num_2)
	fmt.Println(num_1 <= num_2)

	temperature := 19
	if temperature > 30 {
		fmt.Println("It's a hot day!")
	} else if temperature == 30 || temperature > 20 {
		fmt.Println("It's normally warm  day!")
	} else {
		fmt.Println("It's a cold day!")
	}

	//switch statement : in golang , switch statement is only combination of switch and default ( other languages will have swich break default)
	weekday := 3
	switch weekday {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	case 4:
		fmt.Println("Thursday")
	case 5:
		fmt.Println("Friday")
	case 6:
		fmt.Println("Saturday")
	case 7:
		fmt.Println("Sunday")
	default:
		fmt.Println("Invalid day")
	}

	//switch with multiplce cases
	score := 91
	switch {
	case score < 35:
		fmt.Println("Failed")
	case (score >= 35 && score < 50):
		fmt.Println("Pass")
	case (score >= 50 && score < 70):
		fmt.Println("Average")
	case (score >= 70 && score < 90):
		fmt.Println("Good")
	case (score >= 90 && score <= 100):
		fmt.Println("Excellent")
	default:
		fmt.Println("Invalid score")
	}
}
