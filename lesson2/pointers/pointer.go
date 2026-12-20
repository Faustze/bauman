package main

import "fmt"

func sumPointer(a, b *int) {
	*a = *a + 1
	*b = 10
}

func examplePointer() {
	a, b := 1, 2

	fmt.Println("Передача указателей")
	fmt.Printf("До:    a = %d, b = %d\n", a, b)
	fmt.Printf("Адрес a: %p\n", &a)
	fmt.Printf("Адрес b: %p\n", &b)

	sumPointer(&a, &b)

	fmt.Printf("После: a = %d, b = %d\n", a, b)
	fmt.Println("Значения изменились через указатели.")
}
