package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

func main() {
	res, err := http.Get("https://jsonplaceholder.typicode.com/todos/1")
	if err != nil {
		fmt.Println("error in getting response", err)
	}
	defer res.Body.Close()
	data, error := ioutil.ReadAll(res.Body)
	if error != nil {
		fmt.Println("error in reading response", error)
	}
	cdata := string(data)
	id := 1

	fmt.Println(cdata, cdata[id])
}
