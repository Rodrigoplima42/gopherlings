// Exercício 68: Contando com um map
//
// Como uma chave nova começa do zero, contar com um map é simples: basta
// somar 1 na posição da chave.
//
// strings.Fields separa um texto em palavras.

package main

import (
	"strings"

	"gopherlings/teste"
)

func contar(texto string) map[string]int {
	vezes := make(map[string]int)
	for _, palavra := range strings.Fields(texto) {
		vezes[palavra] = 1
	}
	return vezes
}

func main() {
	vezes := contar("o rato roeu o rabo do rato e o rei riu")

	teste.Igual(vezes["o"], 3)
	teste.Igual(vezes["rato"], 2)
	teste.Igual(vezes["rei"], 1)
}
