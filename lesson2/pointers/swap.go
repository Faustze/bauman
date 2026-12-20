package main

import "fmt"

func swap(a, b *int) {
	*a, *b = *b, *a
}

func exampleSwap() {
	a, b := 1, 2

	fmt.Println("Обмен значениями")
	fmt.Printf("До:    a = %d, b = %d\n", a, b)

	swap(&a, &b)

	fmt.Printf("После: a = %d, b = %d\n", a, b)
}
