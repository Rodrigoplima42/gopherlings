// Exercício 28: Switch com condições
//
// Sem um valor depois do nome, o switch testa condições, como uma fila de
// if e else if. É o jeito mais limpo quando são muitas.

package main

import "gopherlings/teste"

func faixa(idade int) string {
	switch idade {
	case idade < 12:
		return "criança"
	case idade < 18:
		return "adolescente"
	default:
		return "adulto"
	}
}

func main() {
	teste.Igual(faixa(8), "criança")
	teste.Igual(faixa(15), "adolescente")
	teste.Igual(faixa(40), "adulto")
}
