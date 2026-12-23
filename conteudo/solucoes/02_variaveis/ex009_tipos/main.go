// Exercício 9: Tipos
//
// Toda variável tem um tipo, que nunca muda. Os mais comuns:
//
//   int      número inteiro           42
//   float64  número com decimais      3.14
//   string   texto                    "oi"
//   bool     verdadeiro ou falso      true
//
// Com var, você pode escrever o tipo: var altura float64 = 1.75

package main

import "gopherlings/teste"

func main() {
	var idade int = 20
	var altura float64 = 1.75
	var nome string = "Ana"

	teste.Igual(idade, 20)
	teste.Igual(altura, 1.75)
	teste.Igual(nome, "Ana")
}
