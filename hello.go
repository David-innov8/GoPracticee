package main

import "fmt"

func add(x int, y int) int {
	return x + y
}

func swap(a, b string) (string, string) {
	return a, b
}

func main() {
	fmt.Println("Hello, World!")
	a, b := swap("asd", "asdasd")
	fmt.Println(a, b)
	fmt.Println(add(2, 4))
}
