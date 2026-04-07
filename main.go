package main

import (
	"encoding/json"
	"fmt"
	"log"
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

	fmt.Println(msg)
	const c3 int64 = 1000
	var dlina int64 = 45 // можно инициализировать после
	//dlina = 45
	shirina := 90 // короткая запись (тип определяется автоматически)
	// недостаток - не можем указать тип, менее читабельно
	var a1, a2, a3 byte = 62, 30, 26
	var r1 rune = 'a'
	var height = 1.5        // тип определяется автоматически
	var weight float64 = 50 // здесь явно указали тип, чтобы после не было ошибки
	var weight2 int64
	var str1 string
	var inputStr string
	//var arr []int
	var m1, m2, m3 float64 = 12.4, 40.6, 76 // задали сразу несколько переменных
	m1, m2 = m2, m1                         // поменяли значения переменных местами
	m1, _, m3 = 10.3, 30, 90                // иногда полезно так переприсвоить значения
	// при этом значение m2 не поменяется

	//var IMT = float64(weight2) / math.Pow(height, IMTpower)
	// или так:
	// IMT := float64(weight2) / math.Pow(height, 2)

	var k1 int64 = dlina + int64(shirina)
	// использовали функцию преобразования в 'float64'
	// а также функцию возведения в степень из пакета 'math'
	str1 = "Это моя первая программа!"
	fmt.Println(str1)
	fmt.Println("Кол-во элементов в массиве:", len(menu))
	fmt.Println(height, weight, weight2, dlina, shirina, k1, m1, m2, m3, int(c3))
	fmt.Printf("%c %c %c \n", a1, a2, a3)    // вывели как ASCII-символы
	fmt.Println("Переменная типа rune:", r1) // выведет десятичное значение ASCII-символа
	//fmt.Println(IMT) // это значение почему-то не вывел
	fmt.Println("-----------------------------")
	printMenu(menu)

	fmt.Scan(&inputStr)
	switch inputStr {
	case "1":
		fmt.Println("Вы выбрали калькулятор ИМТ!")
		app_imt() // здесь сработает "Паника"
	case "2":
		arr := strToArrayInt()
		min := algoritm_min_number(arr)
		fmt.Printf("Минимальное число равно: %d\n", min)

	default:
		fmt.Println("Совпадений не найдено! Завершение работы...")
	}
	fmt.Println("Последняя команда в main()")
}

func printMenu(menu [2]string) {
	fmt.Println("Выберите программу:")
	for i := 0; i < len(menu); i++ {
		fmt.Println(menu[i])
	}
}

func panicHandler() {
	if r := recover(); r != nil { // 'recover()' - встроенная функция
		fmt.Println("Возникла паника. Вызван ее обработчик ... ")
		fmt.Println("Название ошибки: ", r)
	}
}

func strToArrayInt() (arr []int) {
	fmt.Println("Введите неограниченное количество целых чисел, через запятую:")
	var inputStr string
	fmt.Scan(&inputStr)
	inputStr = "[" + inputStr + "]"
	err := json.Unmarshal([]byte(inputStr), &arr)
	if err != nil {
		log.Fatal("Неправильная последовательность чисел!", err)
	}
	return arr
}
