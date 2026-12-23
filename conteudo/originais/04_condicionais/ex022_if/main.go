// Exercício 22: Se
//
// O if roda um bloco só quando a condição é verdadeira. A condição não leva
// parênteses, mas as chaves são obrigatórias, e a { fica na mesma linha.
//
// Saída esperada:
//   Está calor

package main

import "fmt"

func main() {
	temperatura := 32

	if temperatura > 30
	{
		fmt.Println("Está calor")
	}
}
