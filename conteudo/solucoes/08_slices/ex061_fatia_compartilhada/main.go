// Exercício 61: A mesma lista com dois nomes
//
// Um slice não guarda os valores: ele aponta para onde estão. Copiar com =
// ou fatiar não duplica nada, e mudar um muda o outro.
//
// Para ter uma cópia de verdade, use slices.Clone.

package main

import (
	"slices"

	"gopherlings/teste"
)

func main() {
	original := []int{1, 2, 3}

	copia := slices.Clone(original)
	copia[0] = 99

	teste.Igual(copia, []int{99, 2, 3})
	teste.Igual(original, []int{1, 2, 3})
	teste.Igual(slices.Contains(original, 99), false)
}
