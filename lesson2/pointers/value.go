package main

import "fmt"

func sumValue(a, b int) {
	a = a + 1
	b = 10
}

func exampleValue() {
	a, b := 1, 2

	fmt.Println("Передача по значению")
	fmt.Printf("До:    a = %d, b = %d\n", a, b)

	sumValue(a, b)

	fmt.Printf("После: a = %d, b = %d\n", a, b)
	fmt.Println("Исходные значения не изменились.")
}
