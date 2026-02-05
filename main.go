package main

import "fmt"

func main() {
	
	
	//Print 
	fmt.Print("Hello,")
	fmt.Print("World!")

	//Println
	fmt.Println("Hello, World!")

	var num1 int = 10
	var num2 int = 20
	
	fmt.Printf("\nIl numero1 è %d e il numero2 è %d",num1 , num2)

	var num3 float64 = 10.5
	var num4 bool = true
	
	fmt.Printf("\nIl tipo di numero3 è: %T metre quello di numero4 è %T",num3,num4)
	
	fmt.Printf("\nIl valore di num3 è: %f mentre il valore di num4 è %t",num3,num4)

	// Sprintf formatta stringe e ritona in varibili
	stringa := fmt.Sprintf("\nIl valore di num3 è: %f mentre il valore di num4 è %t",num3,num4)
	
	fmt.Println(stringa)

}
