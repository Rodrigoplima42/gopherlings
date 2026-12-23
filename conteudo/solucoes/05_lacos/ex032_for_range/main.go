// Exercício 32: Percorrendo uma lista
//
// O range também percorre listas. A cada volta ele dá duas coisas: a posição
// e o valor.
//
//   for posicao, valor := range lista
//
// Se você só pedir uma, vem a posição. Para ignorar a posição, coloque _ no
// lugar dela.

package main

import "gopherlings/teste"

func main() {
	precos := []int{10, 20, 30}

	soma := 0
	for _, preco := range precos {
		soma += preco
	}

	teste.Igual(soma, 60)
}
