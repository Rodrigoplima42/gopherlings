// Exercício 82: Uma lista de opções
//
// Para um conjunto fixo de opções, crie um tipo e várias constantes. O iota
// vale 0 na primeira linha e soma 1 a cada linha seguinte, sozinho.
//
// Aqui, as opções deveriam valer 0, 1 e 2.

package main

import "gopherlings/teste"

type Tamanho int

const (
	Pequeno Tamanho = iota
	Medio
	Grande
)

func main() {
	teste.Igual(Pequeno, 0)
	teste.Igual(Medio, 1)
	teste.Igual(Grande, 2)
}
