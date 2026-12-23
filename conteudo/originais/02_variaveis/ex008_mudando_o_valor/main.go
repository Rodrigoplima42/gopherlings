// Exercício 8: Mudando o valor
//
// Use := só na primeira vez, para criar. Para dar um novo valor a uma
// variável que já existe, use = sozinho.

package main

import "gopherlings/teste"

func main() {
	pontos := 10
	pontos := 25

	teste.Igual(pontos, 25)
}
