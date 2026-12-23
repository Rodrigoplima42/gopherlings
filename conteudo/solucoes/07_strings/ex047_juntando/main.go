// Exercício 47: Juntando textos
//
// O + junta textos, mas só textos. Para juntar um número, converta-o antes
// com strconv.Itoa, que transforma um int no texto dele.

package main

import (
	"strconv"

	"gopherlings/teste"
)

func main() {
	andar := 7

	placa := "Andar " + strconv.Itoa(andar)

	teste.Igual(placa, "Andar 7")
}
