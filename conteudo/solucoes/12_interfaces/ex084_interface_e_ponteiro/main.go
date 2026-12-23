// Exercício 84: Quem tem o método?
//
// Se o método recebe um ponteiro, quem cumpre a interface é o ponteiro, e não
// o valor.

package main

import "gopherlings/teste"

type Ligavel interface {
	Ligar()
}

type Lampada struct {
	Acesa bool
}

func (l *Lampada) Ligar() {
	l.Acesa = true
}

func main() {
	sala := Lampada{}

	var aparelho Ligavel = &sala
	aparelho.Ligar()

	teste.Igual(sala.Acesa, true)
}
