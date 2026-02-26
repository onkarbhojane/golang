package main

import "fmt"

func main() {
	name := "onkar"
	defer fmt.Println("name is ", name, "age is", age) //error not correct
	age := 20
	fmt.Println("age is ::", age)
}
