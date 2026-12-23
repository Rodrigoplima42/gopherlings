// Exercício 3: Import sobrando
//
// Com mais de um pacote, os imports ficam entre parênteses, um por linha.
//
// O Go é rigoroso: importar algo e não usar é erro, e não só um aviso. Assim
// o código não acumula sujeira.
//
// Saída esperada:
//   Só o necessário

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("Só o necessário")
}
