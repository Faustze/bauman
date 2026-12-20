package main

import "fmt"

func main() {
	var a int = 3
	switch a {
	case 1:
		fmt.Println("1")
	case 2:
		fmt.Println("2")
	case 3, 4:
		fmt.Println("3 or 4")
		fallthrough
	default:
		fmt.Println("Default")
	}
}
