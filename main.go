package main

import "fmt"

func main() {

	b := newBill("Pizza menu")

	fmt.Println(b.format())

}