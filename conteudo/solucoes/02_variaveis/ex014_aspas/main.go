// Exercício 14: Aspas simples e duplas
//
// Aspas duplas guardam um texto de qualquer tamanho, a string. Aspas simples
// guardam um único caractere, que o Go chama de rune.
//
//   letra := 'A'
//   palavra := "Abacaxi"

package main

import "gopherlings/teste"

func main() {
	nome := "Bia"
	inicial := 'B'

	teste.Igual(nome, "Bia")
	teste.Igual(inicial, 'B')
}
