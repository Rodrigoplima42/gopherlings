// Exercício 78: Métodos que mudam o valor
//
// Como em qualquer função, o método recebe uma cópia. Para mudar o próprio
// valor, ele precisa receber um ponteiro: (c *Conta).
//
// Na hora de chamar, nada muda: o Go pega o endereço sozinho.

package main

import "gopherlings/teste"

type Conta struct {
	Saldo int
}

func (c *Conta) Depositar(valor int) {
	c.Saldo += valor
}

func main() {
	conta := Conta{Saldo: 100}
	conta.Depositar(50)

	teste.Igual(conta.Saldo, 150)
}
