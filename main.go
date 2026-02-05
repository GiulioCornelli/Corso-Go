package main

import (
	"fmt"
	"sort"
	"strings"
)

func main() {

	// strings pacchetto per interagire con le stringhe
	prova := "Hello word"

	fmt.Println(strings.Contains(prova, "word"))
	fmt.Println(strings.ToUpper(prova))
	fmt.Println(strings.Index(prova, "word"))

	// sort pacchetto per ordinare slice
	numeri := []int{5, 2, 3, 1, 4, 9, 8, 7, 6, 0}

	sort.Ints(numeri)
	fmt.Println(numeri)

	fmt.Println("posizione numero 5: ", sort.SearchInts(numeri, 5))

}