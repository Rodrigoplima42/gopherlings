// Exercício 88: Uma função para vários tipos
//
// Uma função genérica tem um tipo a definir, entre colchetes, que se resolve
// sozinho em cada chamada. Depois do nome dele vem a regra do que é aceito:
//
//   any           qualquer tipo
//   comparable    tipos que aceitam ==
//   cmp.Ordered   tipos que aceitam < e >

package main

import (
	"cmp"

	"gopherlings/teste"
)

func Menor[T cmp.Ordered](a, b T) T {
	if a < b {
		return a
	}
	return b
}

func main() {
	teste.Igual(Menor(7, 3), 3)
	teste.Igual(Menor("uva", "pera"), "pera")
	teste.Igual(Menor(1.5, 2.5), 1.5)
}
