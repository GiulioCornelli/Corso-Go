package main

import "fmt"

func main() {

	b := newBill("Pizza menu")

	// b.UpdateTip(10)
	// b.addItem("Capricciosa", 6.5)
	// b.addItem("Funghi", 6.0)
	fmt.Println(b.format())

}