// Exercício 92: Contando mais sobre o erro
//
// Ao repassar um erro, vale dizer o que você estava fazendo. O %w do
// fmt.Errorf embrulha o erro original em uma mensagem maior, e errors.Is
// ainda consegue reconhecê-lo lá dentro. Com %v, só o texto é copiado.

package main

import (
	"errors"
	"fmt"

	"gopherlings/teste"
)

var ErrSemSaldo = errors.New("sem saldo")

func pagar(saldo, preco int) error {
	if preco > saldo {
		return fmt.Errorf("ao pagar %d: %v", preco, ErrSemSaldo)
	}
	return nil
}

func main() {
	err := pagar(10, 50)

	teste.Igual(err.Error(), "ao pagar 50: sem saldo")
	teste.Igual(errors.Is(err, ErrSemSaldo), true)
}
