// Exercício 87: Um caso para cada tipo
//
// Para tratar vários tipos, há um switch só para isso. Dentro de cada case, a
// variável já tem o tipo certo:
//
//   switch v := valor.(type) {
//   case int:

package main

import (
	"fmt"

	"gopherlings/teste"
)

func descrever(valor any) string {
	switch v := valor.(type) {
	case int:
		return fmt.Sprintf("o número %d", v)
	case string:
		return fmt.Sprintf("um texto com %d bytes", len(v))
	case bool:
		if v {
			return "verdadeiro"
		}
		return "falso"
	default:
		return "não sei"
	}
}

func main() {
	teste.Igual(descrever(7), "o número 7")
	teste.Igual(descrever("oi"), "um texto com 2 bytes")
	teste.Igual(descrever(true), "verdadeiro")
	teste.Igual(descrever(false), "falso")
	teste.Igual(descrever(1.5), "não sei")
}
