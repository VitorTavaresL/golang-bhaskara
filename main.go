package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println("Hello welcome to basic bhaskara calculator a, b e c")
	a := 0.0
	b := 0.0
	c := 0.0
	fmt.Printf("write a:")
	fmt.Scanf("%f", &a)
	fmt.Printf("write b:")
	fmt.Scanf("%f", &b)
	fmt.Printf("write c:")
	fmt.Scanf("%f", &c)
	delta(a, b, c)

}

func delta(ad float64, bd float64, cd float64) {
	delta := (bd * bd) - 4*ad*cd
	println("delta value is", delta)
	bhaskara(bd, ad, delta)
}

func bhaskara(bb float64, ab float64, deltab float64) {
	x1 := (-bb + math.Sqrt(deltab)) / (2 * ab)
	x2 := (-bb - math.Sqrt(deltab)) / (2 * ab)
	fmt.Println("x1 =", x1)
	fmt.Println("x2 =", x2)
}
