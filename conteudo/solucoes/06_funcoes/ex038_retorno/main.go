// Exercício 38: Devolvendo um valor
//
// O return devolve um resultado para quem chamou. O tipo dele vai depois dos
// parênteses:
//
//   func metade(n float64) float64

package main

import "gopherlings/teste"

func dobro(n int) int {
	return n * 2
}

func main() {
	teste.Igual(dobro(4), 8)
	teste.Igual(dobro(-3), -6)
}
