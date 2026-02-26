package main

import "fmt"

func divide(a, b int) (int, error) {
	return a / b, fmt.Errorf("denominator cant be zero")
}

func main() {
	fmt.Println("error handling")

	res, _ := divide(10, 0)
	fmt.Println(res)
}
