// Exercício 6: Declarando variáveis
//
// Uma variável é um nome para um valor. Ela precisa ser criada antes de ser
// usada. O jeito mais comum é com := , que cria a variável e descobre o tipo
// sozinho:
//
//   cidade := "Recife"
//
// Saída esperada:
//   Ana tem 20 anos

package main

import "fmt"

func main() {
	nome := "Ana"
	idade := 20

	fmt.Println(nome, "tem", idade, "anos")
}
