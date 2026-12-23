// Exercício 80: Uma struct dentro da outra
//
// O Go não tem herança. Em vez disso, um tipo pode incluir outro: basta
// escrever o nome do tipo, sem nome de campo. Os campos e métodos de dentro
// passam a valer também para o de fora.

package main

import "gopherlings/teste"

type Animal struct {
	Nome string
}

func (a Animal) Apresentar() string {
	return "Eu sou " + a.Nome
}

type Cachorro struct {
	// TODO: inclua Animal aqui
	Raca string
}

func main() {
	rex := Cachorro{Animal: Animal{Nome: "Rex"}, Raca: "vira-lata"}

	teste.Igual(rex.Apresentar(), "Eu sou Rex")
	teste.Igual(rex.Nome, "Rex")
	teste.Igual(rex.Raca, "vira-lata")
}
