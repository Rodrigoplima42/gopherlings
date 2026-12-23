// Exercício 95: Segurando um panic
//
// O panic derruba o programa. O recover segura a queda, mas só funciona
// dentro de uma função adiada com defer. Ele devolve o que foi passado ao
// panic, ou nil se não houve nenhum.
//
// Use pouco: para o que pode dar errado no dia a dia, devolva um erro.

package main

import "gopherlings/teste"

func tentar(acao func()) (mensagem string) {
	defer func() {
		if recover() != nil {
			mensagem = "caiu, mas seguimos"
		}
	}()
	acao()
	return "tudo certo"
}

func main() {
	teste.Igual(tentar(func() {}), "tudo certo")
	teste.Igual(tentar(func() { panic("ops") }), "caiu, mas seguimos")
}
