package main

import "fmt"

func simplefunction() {
	fmt.Println("simplefunction")
}
func Add(a int, b int) int {
	return a + b
}
func main() {
	simplefunction()
	res := Add(1, 2)
	fmt.Println(res)
}
