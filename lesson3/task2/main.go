package main

import "fmt"

func main() {
	var number int
	for {
		fmt.Print("Введите номер дня в неделе (от 1 до 7): ")
		fmt.Scanln(&number)
		fmt.Printf("Вы ввели %d\n", number)
		switch number {
		case 1, 2, 3, 4, 5:
			fmt.Println("Рабочий день")
			fallthrough
		case 0:
			fmt.Println("Работаем")
		case 6, 7:
			fmt.Println("Выходной день")
			fallthrough
		case -1:
			fmt.Println("Отдыхаем")
		default:
			fmt.Println("Вне диапазона. Введите цифру от 1 до 7 включительно!")
		}
	}
}
