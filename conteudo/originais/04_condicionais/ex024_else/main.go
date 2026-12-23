// Exercício 24: Senão
//
// O else roda quando a condição do if é falsa. Ele fica na mesma linha da }
// que fecha o if.
//
// Saída esperada:
//   Menor de idade

package main

import "fmt"

func main() {
	idade := 15

	if idade >= 18 {
		fmt.Println("Maior de idade")
	}
	else {
		fmt.Println("Menor de idade")
	}
}
