// Exercício 37: Parâmetros
//
// Parâmetros são os valores que a função recebe. Cada um tem um nome e um
// tipo, com o tipo depois do nome:
//
//   func repetir(texto string, vezes int)
//
// Saída esperada:
//   Olá, Bia! Você tem 3 mensagens.

package main

import "fmt"

func avisar(nome string, mensagens int) {
	fmt.Printf("Olá, %s! Você tem %d mensagens.\n", nome, mensagens)
}

func main() {
	avisar("Bia", 3)
}
