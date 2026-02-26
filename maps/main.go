package main

import "fmt"

func main() {
	studentGrades := make(map[string]int)
	studentGrades["onkar"] = 12
	studentGrades["onkar1"] = 12
	studentGrades["onkar2"] = 12
	studentGrades["onkar3"] = 12
	studentGrades["onkar4"] = 12
	// fmt.Println(studentGrades["onkar"])
	delete(studentGrades, "onkar")
	Grade, Exists := studentGrades["onkar"]
	if Exists {
		fmt.Println(Grade)
	} else {
		fmt.Println("key not found")
	}
}
