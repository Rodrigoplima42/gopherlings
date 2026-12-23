// Exercício 11: Constantes
//
// Uma constante nunca muda depois de criada. Serve para dar nome a valores
// fixos, e o Go garante que ninguém os altere por engano.
//
//   const pi = 3.14
//
// Aqui, a tentativa de mudar está errada: o limite é fixo. Quem deve mudar é
// a velocidade.

package main

import "gopherlings/teste"

func main() {
	const limite = 80
	velocidade := 100

	// Reduz até o limite.
	limite = velocidade

	teste.Igual(velocidade, 80)
	teste.Igual(limite, 80)
}
