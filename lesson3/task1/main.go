package main

import "fmt"

func sum(a, b *int) {
	*a = *a + 1
	*b = 10
	var c string = "local"
	{
		var c int = 123
		fmt.Println(c) // "local 2"
	}
	fmt.Println(c) // global
}

func main() {
	var a int = 1
	var b int = 2
	var pa *int = &a
	var pb *int = &b
	sum(pa, pb)
	fmt.Println(a, b)
}
