package main

import "fmt"

func main() {
	
	// slice (array dinamico)
	var names []string

	names = append(names, "Davide")
	names = append(names, "Marco")
	names = append(names, "Luca")
	names = append(names, "Matteo")
	names = append(names, "Andrea")

	fmt.Println("names: ",names,"lunghezza: ",len(names))

	// array (dimensione fissa)
	var ages [3]int = [3]int{25, 30, 35}

	//ages := [3]int{25, 30, 35} si può scrivere anche così
	fmt.Println("ages: ",ages)


	//range delle slice
	rangeOne := names[1:3] //va dell'elemento 1 fino all'elemento 3 escluso
	rangeTwo := names[2:] //va dall'elemento 2 fino alla fine
	rangeThree := names[:3] //va dall'inizio fino all'elemento 3 escluso

	fmt.Println("rangeOne: ",rangeOne)
	fmt.Println("rangeTwo: ",rangeTwo)
	fmt.Println("rangeThree: ",rangeThree)
	
	mappe()
}