// Exercício 86: Qualquer coisa
//
// any aceita um valor de qualquer tipo. Para usá-lo como o tipo que ele é,
// faça uma afirmação de tipo:
//
//   texto := valor.(string)
//
// Se o tipo for outro, o programa cai. Com dois valores, ele não cai, e o
// segundo diz se deu certo:
//
//   texto, ok := valor.(string)

package main

import "gopherlings/teste"

func comoTexto(valor any) string {
	texto := valor.(string)
	ok := true
	if !ok {
		return "não é texto"
	}
	return texto
}

func main() {
	teste.Igual(comoTexto("oi"), "oi")
	teste.Igual(comoTexto(42), "não é texto")
}
