// Exercício 62: Reservando espaço
//
// make cria um slice sem você listar os valores:
//
//   make([]int, 3)     já com 3 zeros dentro
//   make([]int, 0, 3)  vazio, mas com espaço reservado para 3
//
// Reservar espaço deixa o programa mais rápido quando você já sabe quantos
// itens virão.

package main

import "gopherlings/teste"

func main() {
	quadrados := make([]int, 0, 3)
	for i := range 3 {
		quadrados = append(quadrados, i*i)
	}

	teste.Igual(quadrados, []int{0, 1, 4})
}
