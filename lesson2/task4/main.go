package main

import "fmt"

func main() {
	var age int
	for {
		fmt.Print("Введите возраст пассажира: ")
		fmt.Scanln(&age)
		fmt.Printf("Возраст пассажира: %d\n", age)
		fmt.Println()
		switch {
		case (age > 124) || (age <= 0):
			fmt.Println("Неверный возраст")
		case (age < 7) || (age >= 60):
			fmt.Println("Бесплатно")
		default:
			fmt.Println("50 рублей")
		}
	}
}
