package main

import "fmt"

type Person struct {
	Name           string
	Age            int
	person_contact contact
}

type contact struct {
	email string
	phone int
}

func main() {
	p1 := Person{Name: "onkar", Age: 23, person_contact: contact{email: "onka jsdc", phone: 888}}
	fname := "onkar"
	lname := "bhojane"
	name := fname + lname
	fmt.Println(p1.Name, p1.Age, p1.person_contact.email, p1.person_contact.phone)
	fmt.Println(name)
}
