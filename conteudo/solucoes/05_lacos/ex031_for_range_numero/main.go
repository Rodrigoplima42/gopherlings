// Exercício 31: Um número de voltas
//
// Para repetir um número certo de vezes, há um jeito curto:
//
//   for i := range 3
//
// Cuidado: a contagem começa em 0 e para antes do número. Aqui, i vale 0,
// 1 e 2.
//
// Saída esperada:
//   Volta 1
//   Volta 2
//   Volta 3

package main

import "fmt"

func main() {
	for i := range 3 {
		fmt.Println("Volta", i+1)
	}
}
