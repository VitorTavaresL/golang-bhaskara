package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println("Olá digite os valores de a, b e c")
	a := 0.0
	b := 0.0
	c := 0.0
	fmt.Printf("digite o valor de a:")
	fmt.Scanf("%f", &a)
	fmt.Printf("digite o valor de b:")
	fmt.Scanf("%f", &b)
	fmt.Printf("digite o Valor de c:")
	fmt.Scanf("%f", &c)
	delta(a, b, c)

}

func delta(ad float64, bd float64, cd float64) {
	delta := (bd * bd) - 4*ad*cd
	println("delta é", delta)
	bhaskara(bd, ad, delta)
}

func bhaskara(bb float64, ab float64, deltab float64) {
	x1 := (-bb + math.Sqrt(deltab)) / (2 * ab)
	x2 := (-bb - math.Sqrt(deltab)) / (2 * ab)
	fmt.Println("x1 é:", x1)
	fmt.Println("x2 é:", x2)
}
