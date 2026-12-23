// Exercício 58: Slices crescem
//
// Sem o tamanho entre os colchetes, você tem um slice, que pode crescer. É o
// que se usa no dia a dia.
//
// append acrescenta itens e devolve o slice novo, que você precisa guardar.

package main

import "gopherlings/teste"

func main() {
	compras := []string{"arroz", "feijão"}

	compras = append(compras, "café")

	teste.Igual(compras, []string{"arroz", "feijão", "café"})
}
