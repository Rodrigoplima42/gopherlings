// Exercício 33: Parando e pulando
//
//   break     sai do laço
//   continue  pula para a próxima volta
//
// Some só os números positivos e pare ao encontrar um zero.

package main

import "gopherlings/teste"

func main() {
	numeros := []int{5, -3, 8, 0, 100}

	soma := 0
	for _, n := range numeros {
		if n == 0 {
			break
		}
		if n < 0 {
			continue
		}
		soma += n
	}

	teste.Igual(soma, 13)
}
