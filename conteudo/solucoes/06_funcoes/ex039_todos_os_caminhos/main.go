// Exercício 39: Todo caminho devolve algo
//
// Se a função promete um valor, todos os caminhos dentro dela precisam
// terminar em um return.

package main

import "gopherlings/teste"

func maior(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func main() {
	teste.Igual(maior(3, 7), 7)
	teste.Igual(maior(9, 2), 9)
}
