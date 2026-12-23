// Exercício 26: Variável dentro do if
//
// O if pode criar uma variável antes da condição, separada por ponto e
// vírgula. Ela só existe dentro do if e do else. Fora deles, some.
//
// Saída esperada:
//   Palavra longa
//   A palavra tinha 11 letras

package main

import "fmt"

func main() {
	palavra := "programador"

	if tamanho := len(palavra); tamanho > 8 {
		fmt.Println("Palavra longa")
	}
	fmt.Println("A palavra tinha", tamanho, "letras")
}
