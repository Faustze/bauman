package main

import "fmt"

func reassign(a *int) {
	b := 100

	fmt.Printf("Адрес до:    %p\n", a)

	a = &b

	fmt.Printf("Адрес после: %p\n", a)
	fmt.Printf("Значение внутри функции: %d\n", *a)
}

func exampleReassign() {
	a := 1

	fmt.Println("Изменение самого указателя")
	fmt.Printf("До: a = %d\n", a)

	reassign(&a)

	fmt.Printf("После: a = %d\n", a)
	fmt.Println("Изменилась только копия указателя.")
}
