// Exercício 21: Atalhos de conta
//
// Para mudar uma variável a partir do valor que ela já tem, há um atalho:
//
//   x += 5   é o mesmo que  x = x + 5
//
// Existe também com -, * e /. Cuidado com a ordem dos dois símbolos.

package main

import "gopherlings/teste"

func main() {
	saldo := 100
	saldo =- 30
	saldo =+ 50

	teste.Igual(saldo, 120)
}
