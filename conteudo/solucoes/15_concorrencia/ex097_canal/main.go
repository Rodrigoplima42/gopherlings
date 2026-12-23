// Exercício 97: Conversando por um canal
//
// Goroutines trocam valores por canais:
//
//   c <- 5     envia
//   v := <-c   recebe
//
// Quem envia fica parado até alguém receber. Se quem envia é a própria main,
// ninguém está livre para receber, e o programa trava. O Go percebe e chama
// isso de deadlock.

package main

import "gopherlings/teste"

func main() {
	recados := make(chan string)

	go func() {
		recados <- "cheguei"
	}()

	teste.Igual(<-recados, "cheguei")
}
