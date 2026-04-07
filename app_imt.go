package main

import (
	"errors"
	"fmt"
	"log"
	"math"
)

const IMTpower = 2 // тип - "untyped" (т.е. в нужных ситуациях она конвертиуется в нужный тип как понял автоматически, неявно

// ФУНКЦИЯ ПРОВЕРКИ ИСХОДНЫХ ДАННЫХ
func getUserInput2() (height float64, weight float64, err error) {
	fmt.Println("Введите вес (в кг, например, 80): ")
	fmt.Scan(&weight) // эта функция хочет получить указатель на определенную переменную
	// а не саму переменную. Поэтому перед именем ставим знак '&'
	fmt.Print("Введите рост (в метрах, например, 1.76): ")
	fmt.Scan(&height)
	if height >= 3.0 {
		err = errors.New("height is too big")
	}
	if height == 0 {
		panic("Рост не может быть равным нулю!")
	}
	return height, weight, err // return означает 'выйти из функции'.
}

// ФУНКЦИЯ ВЫЧИСЛЕНИЯ ИНДЕКСА МАССЫ ТЕЛА
func calcIMT2(userH float64, userW float64) (index float64) {
	index = float64(userW) / math.Pow(userH, IMTpower)
	//var IMT = float64(weight2) / math.Pow(height, IMTpower)
	// или так:
	// IMT := float64(weight2) / math.Pow(height, 2)
	return index
}

// ФУНКЦИЯ ВЫВОДА РЕЗУЛЬТАТА
func outputResult(imt float64, result *string) {
	fmt.Println("-----------------------------")
	*result += fmt.Sprintf("Индекс массы тела равен %v", imt) // это называется 'dereferencing'

	/* fmt.Println(result)
	 * fmt.Println(*result)												// это называется 'dereferencing' (получение значения по указателю?)
	 * fmt.Println("Тип переменной result -", reflect.TypeOf(result))
	 * fmt.Print("Индекс массы тела = \n")								// '\n' добавили, т.к. выбрана функция 'Print' (не 'Println')
	 */
}

// ГЛАВНАЯ ФУНКЦИЯ
func app_imt() {
	var result string

	fmt.Println(`__ КАЛЬКУЛЯТОР ИМТ ___`)
	userH, userW, err1 := getUserInput2() // проверка исходных данных
	if err1 != nil {                      // если есть ошибка
		fmt.Println("_ Название ошибки _:", err1)
		log.Fatal(err1) // 'Fatal' эквивалентно команде 'Print', но с последующим вызовом 'os.Exit(1)'
		return
	}

	/* 'return' можем задать, даже если не указали, что функция
	 *  возвращает какие-то значения (как main())
	 *   в данном случае можно было не писать, т.к. выполняется 'log.Fatal()'
	 *	Можно проигнорировать второе возвращаемое значение функции
	 *	tempVar1, _ := getUserInput2()
	 *
	 */

	IMT := calcIMT2(userH, userW) // вычисление ИМТ

	// Альтернативный способ - использовать форматированную строку
	// передав в нее переменные:
	fmt.Printf("Индекс массы тела равен %v\n", IMT)   // вывести как есть       '\n' - означает 'перенести строку'
	fmt.Printf("Индекс массы тела равен %.0f\n", IMT) // округлить до целых
	fmt.Println("РЕЗУЛЬТАТ:")

	if IMT > 25.0 || IMT == 25.0 { // это логическое "ИЛИ"
		fmt.Println("Вам надо худеть!")
	} else if IMT < 18.4 || IMT == 18.4 { // логическое "И" - &&
		fmt.Println("Вам надо поправиться!")
	} else {
		fmt.Println("У вас все нормально!")
	}

	outputResult(IMT, &result) // вывод результата
	// это называется 'referencing'
	// т.е. передаем не строку,
	// а ссылку (указатель) на область в памяти - &result

}
