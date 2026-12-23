// Exercício 49: Printf
//
// O Printf monta um texto com buracos, preenchidos na ordem:
//
//   %s  texto        %d  inteiro
//   %f  decimal      %t  bool
//   %v  qualquer coisa
//
// O \n pula linha, porque o Printf não pula sozinho.
//
// Saída esperada:
//   Caio tem 12 figurinhas

package main

import "fmt"

func main() {
	nome := "Caio"
	figurinhas := 12

	fmt.Printf("%d tem %s figurinhas\n", nome, figurinhas)
}
