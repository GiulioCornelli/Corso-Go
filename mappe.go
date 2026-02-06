package main

import "fmt"

func mappe() {
	
	//mappe
	user := map[string]string{
		"name": "Davide",
		"email": "prova",
		"age": "25",
	}
	
	fmt.Println("mappe tipo 1")
	fmt.Println("user: ",user)
	fmt.Println("name: ",user["name"])
	fmt.Println("email: ",user["email"])
	fmt.Println("age: ",user["age"])
	
	
}
