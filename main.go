package main

import (
	"fmt"
	"math"
	"strings"
)

func sayGreat(n string){
	fmt.Println("Buongiorno  " + n)
}

func cycolNames(names []string, f func(string)){
	for _, name := range names{
		f(name)
	}
}

func areaCerchio(r float64) float64{
	return math.Pi * r * r
}

// ritorna più valori
func gets(name string) (string, bool){
	if strings.Contains(name, "i"){
		return strings.ToUpper(name),true
	}
	return name, false
}	

func main() {
	
	for _, name := range namse{
		prova(name)
	}

}

// per far funzionare il tutto basta scrivere nel terminale go run main.go prova.go