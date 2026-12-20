package main

import "fmt"

func exampleDoublePointer() {
	a := 1
	pa := &a
	ppa := &pa

	fmt.Println("Указатель на указатель")

	fmt.Printf("a   = %d, тип: %T\n", a, a)
	fmt.Printf("pa  = %p, тип: %T\n", pa, pa)
	fmt.Printf("ppa = %p, тип: %T\n", ppa, ppa)

	fmt.Printf("До: a = %d\n", a)

	**ppa = 100

	fmt.Printf("После: a = %d\n", a)
}
