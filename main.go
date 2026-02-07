package main

import "fmt"

func cambia1(n string){
	// in questo caso non cambia, perché non passo per riferimento, ma è come se passasse una "copia" del valore
	n = "Filippo"
}

func aggintaMenu(m map[string]float64){
	// nelle map è diverso, perchè "m" in questo caso è un riferimento alla mappa, e ogni valore è in una cella di memoria diversa
	m["Margherita"] = 5.
}

func cambia2(n *string){
	// qui gli abbimo passato il riferimento alla cella di memoria di name, cambiandoli poi il valore 
	*n = "Filippo"
}

func main() {

	name := "Davide"
	
	// passaggio per valore 
	cambia1(name)
	fmt.Println(name)
	


	m := &name
	fmt.Println("indirizzo di m",m)
	fmt.Println("il valore di m",*m)

	//passaggio per riferimento
	cambia2(m) // così gli abbiamo passato m, che in realtà è un riferimento alla cella di memoria di name
	fmt.Println(name)

	
	
	// mappe 
	menu := map[string]float64{
		"Funghi": 6.00,
		"Diavola": 7.00,
		"Capricciosa": 6.50,
	}
	
	aggintaMenu(menu)
	fmt.Println(menu)
	

}