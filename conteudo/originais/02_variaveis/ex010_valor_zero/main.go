// Exercício 10: Valor zero
//
// Em Go, nenhuma variável fica sem valor. Se você não der um, ela começa com
// o valor zero do tipo dela:
//
//   números  0
//   string   ""  (texto vazio)
//   bool     false
//
// Aqui o código está certo. Corrija os valores esperados, à direita.

package main

import "gopherlings/teste"

func main() {
	var pontos int
	var nome string
	var ligado bool

	teste.Igual(pontos, 1)
	teste.Igual(nome, "nada")
	teste.Igual(ligado, true)
}
