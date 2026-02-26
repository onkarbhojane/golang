package main

import "fmt"

func main() {
	number := []int{1, 2, 2, 2, 2, 2}
	number = append(number, 5, 6, 6, 6, 7, 7, 7)
	fmt.Println(number)
	fmt.Println("len ::", len(number))
	fmt.Println("capacity ::", cap(number))
}
