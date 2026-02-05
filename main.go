package main

import "fmt"

func main() {
	
	//while
	fmt.Println("while")
	x := 0
	for x <10{
		fmt.Println(x)
		x++
	}

	// fro normale 
	fmt.Println("for normale")
	for i := 0; i < 10; i++ {
		fmt.Println(i)
	}

	// forech
	fmt.Println("forech")
	names := []string{"Davide", "Marco", "Luca", "Andrea"}
	for index, name := range names {
		fmt.Println(index, name)
	}
	
	// for _, name := range names { se non vuoi l'indice puoi usare _
	// 	fmt.Println(name)
	// }
}