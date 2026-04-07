package main

import (
	"fmt"
)

var msg string // создали глобальную переменную
var menu = [...]string{
	"[1] - Калькулятор Индекса массы тела",
	"[2] - Алгоритм поиска минимального числа",
}

func init() {
	msg = "Значение глобальной переменной, заданной в функции init()"
}

func main() {
	defer panicHandler()

	var inputStr string

	fmt.Println("-----------------------------")
	printMenu(menu)

	fmt.Scan(&inputStr)
	switch inputStr {
	case "1": // Калькулятор ИМТ
		app_imt()
	case "2": // Алгоритм поиска минимального числа
		min := algoritm_min_number()
		fmt.Printf("Минимальное число равно: %d\n", min)
	default:
		fmt.Println("Совпадений не найдено! Завершение работы...")
	}
}

// ФУНКЦИЯ ВЫВОДА МЕНЮ
func printMenu(menu [2]string) {
	fmt.Println("Выберите программу:")
	for i := 0; i < len(menu); i++ {
		fmt.Println(menu[i])
	}
}

// ФУНКЦИЯ 'ОБРАБОТЧИК ПАНИКИ'
func panicHandler() {
	if r := recover(); r != nil { // 'recover()' - встроенная функция
		fmt.Println("\n-----------------------------")
		fmt.Println("Сработала паника через 'defer' (если, например, введены буквы в калькуляторе). Вызван ее обработчик ... ")
		fmt.Println("Название ошибки: ", r)
	}
}

func narabotkiForFuture() {
	var numbers []int // это тип "slice (срез)"
	var str1 string
	var r1 rune = 'a'
	str1 = "Это моя первая программа!"

	const c3 int64 = 1000
	var dlina int64 = 45 // можно инициализировать после
	//dlina = 45
	shirina := 90 // короткая запись (тип определяется автоматически)
	// недостаток - не можем указать тип, менее читабельно
	var a1, a2, a3 byte = 62, 30, 26
	var height = 1.5        // тип определяется автоматически
	var weight float64 = 50 // здесь явно указали тип, чтобы после не было ошибки
	var weight2 int64
	var m1, m2, m3 float64 = 12.4, 40.6, 76 // задали сразу несколько переменных
	m1, m2 = m2, m1                         // поменяли значения переменных местами
	m1, _, m3 = 10.3, 30, 90                // иногда полезно так переприсвоить значения
	// при этом значение m2 не поменяется
	var k1 int64 = dlina + int64(shirina) // использовали функцию преобразования в 'float64'

	fmt.Println(msg)
	fmt.Println(height, weight, weight2, dlina, shirina, k1, m1, m2, m3, int(c3))
	fmt.Printf("Переменные 'byte' вывели как ASCII: %c %c %c \n", a1, a2, a3) // вывели как ASCII-символы
	fmt.Println(str1)
	fmt.Println("Кол-во элементов в массиве:", len(menu))
	fmt.Println("Переменная типа rune:", r1) // выведет десятичное значение ASCII-символа

	func() {
		fmt.Println("Это анонимная функция!", numbers)
	}()

}
