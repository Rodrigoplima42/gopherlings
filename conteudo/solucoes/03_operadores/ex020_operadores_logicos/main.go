// Exercício 20: E, ou, não
//
//   a && b  verdadeiro se os dois forem
//   a || b  verdadeiro se pelo menos um for
//   !a      o contrário de a
//
// Para entrar no brinquedo é preciso ter altura e ter ingresso.

package main

import "gopherlings/teste"

func podeEntrar(altura float64, temIngresso bool) bool {
	return altura >= 1.4 && temIngresso
}

func main() {
	teste.Igual(podeEntrar(1.6, true), true)
	teste.Igual(podeEntrar(1.6, false), false)
	teste.Igual(podeEntrar(1.2, true), false)
}
