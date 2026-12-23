// Exercício 34: Acumulando um resultado
//
// Um laço costuma ir juntando o resultado em uma variável criada antes dele.
// O valor inicial dela importa: deve ser um que não atrapalhe a conta.
//
// O fatorial de 5 é 1 x 2 x 3 x 4 x 5.

package main

import "gopherlings/teste"

func fatorial(n int) int {
	resultado := 1
	for i := 1; i <= n; i++ {
		resultado *= i
	}
	return resultado
}

func main() {
	teste.Igual(fatorial(5), 120)
	teste.Igual(fatorial(1), 1)
}
