// Exercício 90: Verificando o erro
//
// Em Go, um erro é um valor comum, devolvido junto com o resultado. Quem
// chama verifica logo em seguida se ele não é nil:
//
//   if err != nil {
//
// É a linha mais escrita em Go.

package main

import (
	"fmt"
	"strconv"

	"gopherlings/teste"
)

func lerIdade(texto string) string {
	idade, err := strconv.Atoi(texto)
	if err == nil {
		return "idade inválida"
	}
	return fmt.Sprintf("%d anos", idade)
}

func main() {
	teste.Igual(lerIdade("30"), "30 anos")
	teste.Igual(lerIdade("trinta"), "idade inválida")
}
