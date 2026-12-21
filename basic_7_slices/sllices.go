package main

import "fmt"

func main() {

	//declaration of slices
	var numbers []int
	numbers = []int{11, 22, 33, 44, 55}
	numbers = append(numbers, 66)
	fmt.Println(numbers)

	//declaration and initialization of slices
	numbers2 := []int{1, 2, 3, 4, 5}
	fmt.Println(numbers2)
	//appending to existing slice
	numbers2 = append(numbers2, 121)
	fmt.Println(numbers2)

	//extracting slice from existing array
	dummyarr := [5]int{11, 22, 33, 44, 55}
	dummyarrslice := dummyarr[1:4]
	fmt.Println(dummyarrslice)

}
