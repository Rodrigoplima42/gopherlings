// Exercício 91: Criando um erro
//
// errors.New cria um erro com uma mensagem. A função devolve o resultado e o
// erro: quando dá certo, o erro é nil. Quando dá errado, o resultado é o
// valor zero.

package main

import (
	"errors"

	"gopherlings/teste"
)

func dividir(a, b int) (int, error) {
	// TODO: se b for 0, devolva 0 e um erro com a mensagem "divisão por zero"
	return a / b, nil
}

func main() {
	resultado, err := dividir(10, 2)
	teste.Igual(resultado, 5)
	teste.Igual(err, nil)

	_, err = dividir(1, 0)
	teste.Igual(err, errors.New("divisão por zero"))
}
