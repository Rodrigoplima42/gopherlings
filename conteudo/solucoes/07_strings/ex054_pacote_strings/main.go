// Exercício 54: O pacote strings
//
// As funções do pacote strings não alteram o texto que recebem: devolvem um
// novo. Se você não guardar o resultado, ele se perde.
//
//   strings.TrimSpace(s)  tira os espaços das pontas
//   strings.ToUpper(s)    passa para maiúsculas

package main

import (
	"strings"

	"gopherlings/teste"
)

func main() {
	cupom := "  natal10 "

	cupom = strings.TrimSpace(cupom)
	cupom = strings.ToUpper(cupom)

	teste.Igual(cupom, "NATAL10")
}
