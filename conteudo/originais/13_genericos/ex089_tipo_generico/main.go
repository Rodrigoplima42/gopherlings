// Exercício 89: Um tipo genérico
//
// Structs também podem ter um tipo a definir. Nos métodos, repita o T depois
// do nome do tipo: (p *Pilha[T]).
//
// Em uma pilha, o último a entrar é o primeiro a sair.

package main

import "gopherlings/teste"

type Pilha[T any] struct {
	itens []T
}

func (p *Pilha[T]) Empilhar(item T) {
	p.itens = append(p.itens, item)
}

func (p *Pilha[T]) Desempilhar() T {
	ultimo := len(p.itens) - 1
	item := p.itens[ultimo]
	// TODO: tire o último item da pilha
	return item
}

func main() {
	var pratos Pilha[string]
	pratos.Empilhar("fundo")
	pratos.Empilhar("raso")

	teste.Igual(pratos.Desempilhar(), "raso")
	teste.Igual(pratos.Desempilhar(), "fundo")
}
