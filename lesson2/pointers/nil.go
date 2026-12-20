package main

import "fmt"

func increment(a *int) {
	if a == nil {
		fmt.Println("Ошибка: указатель равен nil")
		return
	}

	*a++
}

func exampleNil() {
	var a *int

	fmt.Println("Нулевой указатель")
	fmt.Printf("Указатель: %p\n", a)
	fmt.Printf("Равен nil: %t\n", a == nil)

	increment(a)
}
