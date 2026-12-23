// Exercício 73: Ponteiro para nada
//
// Um ponteiro que não aponta para nada vale nil. Seguir um ponteiro nil
// derruba o programa, então confira antes.

package main

import "gopherlings/teste"

func valorOuZero(p *int) int {
	// TODO: se p for nil, devolva 0
	return *p
}

func main() {
	n := 8

	teste.Igual(valorOuZero(&n), 8)
	teste.Igual(valorOuZero(nil), 0)
}
