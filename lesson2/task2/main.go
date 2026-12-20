package main

import "fmt"

func main() {
	a := 0.100000000000001 // a типа float64
	if b := float32(a); b > float32(0.1) {
		fmt.Println("YES!")
	}
	fmt.Println(b)
}
