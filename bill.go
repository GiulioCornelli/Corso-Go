package main

import "fmt"

// in go non esistono gli oggetti, ma esistono le strutture
type bill struct {
	name  string
	items map[string]float64
	tip   float64
}

func newBill(name string) bill {
	b := bill{
		name:  name,
		items: map[string]float64{"Capricciosa": 6.5, "Diavola": 7, "Funghi": 6, "Margherita": 5.5},
		tip:   0,
	}
	return b
}

// aggiunge il metodo format alla struttura bill 
func (b bill) format() string {
	fs := "Bill Breakdown: \n"
	var total float64 = 0
	for k, v := range b.items {
		fs += fmt.Sprintf("%-25v ...$%0.2f\n", k+":", v)
		total += v
	}

	fs += fmt.Sprintf("Tip: $%0.2f\n", b.tip)
	fs += fmt.Sprintf("Total: $%0.2f", (b.tip + total))
	return fs
}

func (b *bill) UpdateTip(tip float64) {
	b.tip = tip
}

func (b *bill) addItem(name string, price float64) {
	b.items[name] = price
}
