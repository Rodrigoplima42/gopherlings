// Exercício 48: A armadilha do string()
//
// string(65) não dá "65": dá "A", a letra de código 65. É um engano tão comum
// que o Go tem uma ferramenta que avisa, o go vet. O gopherlings a usa em
// todos os exercícios.

package main

import (
	"strconv"

	"gopherlings/teste"
)

func main() {
	dia, ano := 15, 2009

	teste.Igual(strconv.Itoa(dia), "15")

	texto := strconv.Itoa(ano)

	teste.Igual(texto, "2009")
}
