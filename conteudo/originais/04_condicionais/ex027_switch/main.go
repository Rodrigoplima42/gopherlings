// Exercício 27: Escolhendo entre valores
//
// O switch compara um valor com várias opções. Em Go, cada case termina
// sozinho: ele não continua no de baixo, como em C ou Java. Para um mesmo
// resultado em vários casos, separe os valores com vírgula:
//
//   case "a", "e", "i":

package main

import "gopherlings/teste"

func tipoDeDia(dia string) string {
	switch dia {
	case "sábado":
	case "domingo":
		return "descanso"
	default:
		return "trabalho"
	}
	return "?"
}

func main() {
	teste.Igual(tipoDeDia("domingo"), "descanso")
	teste.Igual(tipoDeDia("sábado"), "descanso")
	teste.Igual(tipoDeDia("terça"), "trabalho")
}
