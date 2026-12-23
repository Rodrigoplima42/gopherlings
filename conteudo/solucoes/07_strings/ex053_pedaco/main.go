// Exercício 53: Um pedaço do texto
//
// texto[a:b] pega o pedaço que começa na posição a e vai até antes da b. As
// posições começam em 0.
//
//   g o l a n g
//   0 1 2 3 4 5
//
// Sem o primeiro número, começa do início. Sem o segundo, vai até o fim.

package main

import "gopherlings/teste"

func main() {
	data := "25/12/2026"

	dia := data[0:2]
	ano := data[6:]

	teste.Igual(dia, "25")
	teste.Igual(ano, "2026")
}
