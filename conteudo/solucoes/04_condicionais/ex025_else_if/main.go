// Exercício 25: Uma condição depois da outra
//
// Com else if, o Go testa as condições de cima para baixo e fica com a
// primeira que for verdadeira. A ordem importa.

package main

import "gopherlings/teste"

func conceito(nota int) string {
	if nota >= 9 {
		return "ótimo"
	} else if nota >= 7 {
		return "bom"
	} else if nota >= 5 {
		return "regular"
	}
	return "ruim"
}

func main() {
	teste.Igual(conceito(10), "ótimo")
	teste.Igual(conceito(7), "bom")
	teste.Igual(conceito(5), "regular")
	teste.Igual(conceito(2), "ruim")
}
