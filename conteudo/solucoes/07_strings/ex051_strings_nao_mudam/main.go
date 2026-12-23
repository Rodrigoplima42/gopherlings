// Exercício 51: Textos não mudam
//
// Depois de criada, uma string não pode ser alterada por dentro. O que se faz
// é criar outra. strings.Replace devolve um texto novo com a troca feita:
//
//   strings.Replace(texto, "velho", "novo", 1)
//
// O 1 é o número máximo de trocas.

package main

import (
	"strings"

	"gopherlings/teste"
)

func main() {
	palavra := "gato"

	palavra = strings.Replace(palavra, "g", "p", 1)

	teste.Igual(palavra, "pato")
}
