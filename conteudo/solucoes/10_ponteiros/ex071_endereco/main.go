// Exercício 71: Onde o valor mora
//
// Um ponteiro guarda o endereço de um valor, e não o valor.
//
//   &x  o endereço de x
//   *p  o valor que está no endereço p
//
// O tipo *int é "ponteiro para um int".

package main

import "gopherlings/teste"

func main() {
	pontos := 10

	var p *int = &pontos
	*p = 50

	teste.Igual(pontos, 50)
}
