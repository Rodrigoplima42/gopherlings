// Exercício 74: Cópia ou o mesmo?
//
// Atribuir uma struct a outra variável copia tudo. Atribuir um ponteiro
// copia só o endereço, e as duas passam a falar do mesmo valor.
//
// Aqui, jogador e lider deveriam ser a mesma pessoa.

package main

import "gopherlings/teste"

type Jogador struct {
	Nome   string
	Pontos int
}

func main() {
	jogador := Jogador{Nome: "Lia", Pontos: 10}
	lider := &jogador

	// Para um ponteiro, o Go aceita lider.Pontos direto, sem o *.
	lider.Pontos += 5

	teste.Igual(lider.Pontos, 15)
	teste.Igual(jogador.Pontos, 15)
}
