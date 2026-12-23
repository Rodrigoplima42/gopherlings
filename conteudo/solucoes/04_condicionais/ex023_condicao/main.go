// Exercício 23: A condição é um bool
//
// Em algumas linguagens, qualquer número diferente de zero vale como
// verdadeiro. Em Go, não: a condição precisa ser um bool, como o resultado
// de uma comparação.
//
// Saída esperada:
//   Há itens no carrinho

package main

import "fmt"

func main() {
	itens := 3

	if itens > 0 {
		fmt.Println("Há itens no carrinho")
	}
}
