package main

import (
	"fmt"
	"slices"
)

func slicesExample() {
	//slice literal
	// var my_slice = []int{1, 2, 3}
	// fmt.Println(my_slice)

	// my_slice[1] = 25
	// fmt.Println(my_slice)
	// fmt.Println(my_slice[1])

	// var zero_slice []int
	// var other_zero_slice []int

	// fmt.Println(zero_slice == nil)
	// fmt.Println(other_zero_slice == nil)
	// no se pueden conparar
	// fmt.Println(zero_slice == other_zero_slice)

	x := []int{1, 2, 3, 4, 5}
	y := []int{1, 2, 3, 4, 5}
	z := []int{1, 2, 3, 4, 5, 6}
	// s := []string{"a", "b", "c", "d"}

	fmt.Println(slices.Equal(x, y))
	fmt.Println(slices.Equal(x, z))
	// fmt.Println(slices.Equal(x, s)) // No compila

}
