package main

import (
	"fmt"
)

//var numbers []int   // это тип "slice (срез)"

func algoritm_min_number(numbers []int) int {

	func() {
		fmt.Println("Это анонимная функция!")
	}()

	/* 	// РАБОТА С ДВУМЕРНОЙ МАТРИЦЕЙ
	   	matrix := make([][]int, 10)
	   	for i := 0; i < 10; i++ {
	   		for j := 0; j < 10; j++ {
	   			matrix[i] = make([]int, 10)
	   			matrix[i][j] = i
	   		}
	   		fmt.Println(matrix[i])
	   	}
	   	fmt.Println("")
	   	// РАБОТА С ДВУМЕРНОЙ МАТРИЦЕЙ
	   	matrix2 := make([][]int, 10)
	   	for i := 0; i < 10; i++ {
	   		for j := 0; j < 10; j++ {
	   			matrix2[j] = make([]int, 10)
	   			matrix2[j][i] = i
	   		}
	   		fmt.Println(matrix2[i])
	   	} */

	if len(numbers) == 0 {
		return 0
	}
	min := numbers[0] // первоначально приняли так
	for _, number := range numbers {
		if number < min {
			min = number
		}
	}
	return min

}
