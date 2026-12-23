// Exercício 79: Funções que criam
//
// O Go não tem construtores. O costume é uma função que começa com Novo (em
// inglês, New) e devolve o valor já pronto para usar.

package main

import "gopherlings/teste"

type Agenda struct {
	contatos map[string]string
}

func NovaAgenda() *Agenda {
	return &Agenda{contatos: make(map[string]string)}
}

func (a *Agenda) Salvar(nome, telefone string) {
	a.contatos[nome] = telefone
}

func main() {
	agenda := NovaAgenda()
	agenda.Salvar("Bia", "99999-0000")

	teste.Igual(agenda.contatos["Bia"], "99999-0000")
}
