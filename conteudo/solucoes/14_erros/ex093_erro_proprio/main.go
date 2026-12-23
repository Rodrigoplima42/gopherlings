// Exercício 93: Um tipo de erro seu
//
// Qualquer tipo com o método Error() string é um erro. Assim ele pode levar
// dados, e não só uma mensagem.
//
// errors.As procura um erro de um tipo e, se achar, o guarda na variável.

package main

import (
	"errors"
	"fmt"

	"gopherlings/teste"
)

type ErroIdade struct {
	Idade int
}

func (e ErroIdade) Error() string {
	return fmt.Sprintf("idade inválida: %d", e.Idade)
}

func cadastrar(idade int) error {
	if idade < 0 {
		return ErroIdade{Idade: idade}
	}
	return nil
}

func main() {
	err := cadastrar(-5)

	var problema ErroIdade
	teste.Igual(errors.As(err, &problema), true)
	teste.Igual(problema.Idade, -5)
	teste.Igual(fmt.Sprint(err), "idade inválida: -5")
}
