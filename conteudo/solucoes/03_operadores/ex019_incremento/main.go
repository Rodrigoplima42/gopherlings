// Exercício 19: Somando um
//
// x++ soma 1 em x, e x-- tira 1. Em Go, eles são instruções completas: ficam
// sozinhos na linha e não entram no meio de uma conta.

package main

import "gopherlings/teste"

func main() {
	visitas := 9
	visitas++
	total := visitas

	teste.Igual(total, 10)
}
