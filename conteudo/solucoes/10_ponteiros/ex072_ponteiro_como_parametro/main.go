// Exercício 72: Mudando o valor de quem chamou
//
// Uma função recebe cópias. Para mudar uma variável de quem chamou, ela
// precisa receber o endereço dela.

package main

import "gopherlings/teste"

func curar(vida *int) {
	*vida += 20
}

func main() {
	vida := 50
	curar(&vida)

	teste.Igual(vida, 70)
}
