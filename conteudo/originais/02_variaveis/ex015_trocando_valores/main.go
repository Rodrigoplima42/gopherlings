// Exercício 15: Várias de uma vez
//
// Dá para criar ou mudar várias variáveis na mesma linha:
//
//   x, y := 1, 2
//
// O Go lê todos os valores da direita antes de guardar o primeiro. Por isso,
// trocar duas variáveis de lugar cabe em uma linha só.

package main

import "gopherlings/teste"

func main() {
	a, b := "chá", "café"

	// Era para trocar as duas de lugar, mas o valor de a se perde.
	a = b
	b = a

	teste.Igual(a, "café")
	teste.Igual(b, "chá")
}
