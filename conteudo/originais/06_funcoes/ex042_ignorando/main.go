// Exercício 42: Ignorando um valor
//
// Se você não precisa de um dos valores, não dá para deixar uma variável sem
// uso. Coloque _ no lugar dela: ele recebe o valor e o joga fora.

package main

import (
	"slices"

	"gopherlings/teste"
)

func extremos(numeros []int) (menor, maior int) {
	return slices.Min(numeros), slices.Max(numeros)
}

func main() {
	menor, maior := extremos([]int{4, 9, 1})

	teste.Igual(maior, 9)
}
