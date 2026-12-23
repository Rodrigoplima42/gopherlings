// Exercício 63: Mudando os itens no laço
//
// No for com range, a variável é uma cópia do item. Mudar a cópia não muda a
// lista. Para isso, use a posição.

package main

import "gopherlings/teste"

func main() {
	precos := []int{10, 20, 30}

	// Dobra todos os preços.
	for _, preco := range precos {
		preco *= 2
	}

	teste.Igual(precos, []int{20, 40, 60})
}
