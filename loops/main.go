package main

import "fmt"

func main() {
	arr := []int{1, 2, 3, 4, 5, 5, 6, 6, 6}
	for index, value := range arr {
		fmt.Println("the index is ::", index, " and value is ::", value)
		arr = append(arr, 7)
	}
}
