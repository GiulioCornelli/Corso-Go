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
	names := []string{"Davide", "Giovanni", "Luca"}
	cycolNames(names, sayGreat) // così facendo si può passare una funzione ad un altra funzione

	area1 := areaCerchio(5.23)
	area2 := areaCerchio(6)
	fmt.Printf("L'area del primo cerchio è %0.3f metr quella del secondo è %0.3f\n", area1, area2)

	name, ok := gets("Alessandra")
	fmt.Printf("Il nome %s, contiene la lettera i? %t\n", name, ok)
}