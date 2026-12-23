// Exercício 65: Ordenando
//
// O pacote slices tem o que mais se usa com listas:
//
//   slices.Sort(s)         ordena a própria lista e não devolve nada
//   slices.Contains(s, x)  diz se x está na lista
//   slices.Reverse(s)      inverte a própria lista

package main

import (
	"slices"

	"gopherlings/teste"
)

func main() {
	notas := []int{7, 10, 4}

	notas = slices.Sort(notas)

	teste.Igual(notas, []int{4, 7, 10})
	teste.Igual(slices.Contains(notas, 10), true)
}
