package main

import "fmt"

func main() {
	var day int
	fmt.Scan(&day)
	switch day {
	case 1:
		fmt.Println("monday")
	case 2:
		fmt.Println("tuesday")
	case 3:
		fmt.Println("wednesday")
	default:
		fmt.Print("invalid day")
	}
	fmt.Println("this is complete program")
}
