// Exercício 46: Uma função que chama a si mesma
//
// Isso é recursão. Ela precisa de um caso em que não se chama mais, senão
// nunca acaba.
//
// A soma até 4 é 4 + a soma até 3, que é 3 + a soma até 2...

package main

import "gopherlings/teste"

func somaAte(n int) int {
	// TODO: quando n for 0, devolva 0
	return n + somaAte(n-1)
}

func main() {
	teste.Igual(somaAte(4), 10)
	teste.Igual(somaAte(100), 5050)
}
