// Exercício 98: Fechando o canal
//
// Um for com range recebe de um canal até ele ser fechado com close(canal).
// Quem fecha é quem envia, quando não há mais nada para enviar.

package main

import "gopherlings/teste"

func contar(ate int, numeros chan int) {
	for i := range ate {
		numeros <- i + 1
	}
	// TODO: avise que acabou
}

func main() {
	numeros := make(chan int)
	go contar(4, numeros)

	soma := 0
	for n := range numeros {
		soma += n
	}

	teste.Igual(soma, 10)
}
