// Exercício 45: Funções que lembram
//
// Uma função criada dentro de outra enxerga as variáveis de fora e continua
// com elas depois. Aqui, cada contador deveria lembrar em que número está.

package main

import "gopherlings/teste"

func novoContador() func() int {
	return func() int {
		n := 0
		n++
		return n
	}
}

func main() {
	proximo := novoContador()
	proximo()
	proximo()
	teste.Igual(proximo(), 3)

	outro := novoContador()
	teste.Igual(outro(), 1)
}
