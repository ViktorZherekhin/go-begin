package main

import (
	"encoding/json"
	"fmt"
	"log"
)

func algoritm_min_number() int {
	var numbers []int
	var inpstr string
	fmt.Println("Введите неограниченное количество целых чисел, через запятую:")
	fmt.Scan(&inpstr)
	inpstr = "[" + inpstr + "]"
	err := json.Unmarshal([]byte(inpstr), &numbers) // Функция преобразования строки в массив
	if err != nil {
		log.Fatal("Неправильная последовательность чисел!", err)
	}
	//numbers := arr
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
