// Exercício 76: A vírgula do último item
//
// Quando uma lista de valores ocupa várias linhas, até o último item leva
// vírgula. Assim, dá para acrescentar outro depois sem mexer na linha de cima.

package main

import "gopherlings/teste"

type Filme struct {
	Nome string
	Ano  int
}

func main() {
	filme := Filme{
		Nome: "Central do Brasil",
		Ano:  1998,
	}

	teste.Igual(filme.Nome, "Central do Brasil")
	teste.Igual(filme.Ano, 1998)
}
