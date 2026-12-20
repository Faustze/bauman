package main

import "fmt"

func sumAlias(a, b *int) {
	*a = *a + 1
	*b = *b + 10
}

func exampleAlias() {
	a := 1

	fmt.Println("Передача одного адреса дважды")
	fmt.Printf("До: a = %d\n", a)
	fmt.Printf("Адрес a: %p\n", &a)

	sumAlias(&a, &a)

	fmt.Printf("После: a = %d\n", a)
	fmt.Println("Оба указателя ссылаются на одну переменную.")
}
