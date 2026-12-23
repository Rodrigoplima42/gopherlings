// Exercício 30: Enquanto
//
// O Go só tem o for. Com uma condição sozinha, ele repete enquanto ela for
// verdadeira, como o while de outras linguagens.
//
// Se nada mudar a condição, o laço nunca acaba.
//
// Saída esperada:
//   3
//   2
//   1
//   Fogo!

package main

import "fmt"

func main() {
	contagem := 3
	for contagem > 0 {
		fmt.Println(contagem)
		// TODO: chegue mais perto do zero
	}
	fmt.Println("Fogo!")
}
