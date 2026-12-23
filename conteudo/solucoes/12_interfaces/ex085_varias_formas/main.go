// Exercício 85: Tipos diferentes na mesma lista
//
// Uma lista de uma interface aceita qualquer tipo que a cumpra. Cada item
// responde do seu jeito.
//
// Falta o Gato aprender a falar.

package main

import "gopherlings/teste"

type Falante interface {
	Falar() string
}

type Cachorro struct{}

func (c Cachorro) Falar() string { return "Au!" }

type Gato struct{}

func (g Gato) Falar() string { return "Miau!" }

func main() {
	bichos := []Falante{Cachorro{}, Gato{}}

	var sons []string
	for _, b := range bichos {
		sons = append(sons, b.Falar())
	}

	teste.Igual(sons, []string{"Au!", "Miau!"})
}
