package main

import "fmt"

func main() {
	for {
		var choice int

		fmt.Println("\n========== УКАЗАТЕЛИ В GO ==========")
		fmt.Println("1. Передача по значению")
		fmt.Println("2. Передача указателей")
		fmt.Println("3. Передача одного адреса дважды")
		fmt.Println("4. Изменение самого указателя")
		fmt.Println("5. Обмен значениями (swap)")
		fmt.Println("6. Нулевой указатель (nil)")
		fmt.Println("7. Указатель на указатель")
		fmt.Println("0. Выход")
		fmt.Println("====================================")
		fmt.Print("Выберите пример: ")

		if _, err := fmt.Scanln(&choice); err != nil {
			fmt.Println("Ошибка ввода")
			return
		}

		fmt.Println()

		switch choice {
		case 1:
			exampleValue()
		case 2:
			examplePointer()
		case 3:
			exampleAlias()
		case 4:
			exampleReassign()
		case 5:
			exampleSwap()
		case 6:
			exampleNil()
		case 7:
			exampleDoublePointer()
		case 0:
			fmt.Println("Выход из программы")
			return
		default:
			fmt.Println("Неверный номер примера")
		}
	}
}
