// Exercício 16: A ordem das contas
//
// Como na matemática, * e / vêm antes de + e -. Parênteses mudam a ordem.

package main

import "gopherlings/teste"

func main() {
	nota1, nota2 := 7.0, 9.0

	media := (nota1 + nota2) / 2

	teste.Igual(media, 8)
}
