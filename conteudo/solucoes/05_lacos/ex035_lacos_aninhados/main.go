// Exercício 35: Um laço dentro do outro
//
// Para cada volta do laço de fora, o de dentro dá todas as voltas dele.
//
// Desenhe uma escada: a linha 1 tem um asterisco, a 2 tem dois...
//
// Saída esperada:
//   *
//   **
//   ***
//   ****

package main

import "fmt"

func main() {
	for linha := 1; linha <= 4; linha++ {
		for coluna := 1; coluna <= linha; coluna++ {
			fmt.Print("*")
		}
		fmt.Println()
	}
}
