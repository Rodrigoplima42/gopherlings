// Exercício 56: Lendo do teclado
//
// O bufio.Scanner lê o que a pessoa digita, linha por linha. São dois passos:
// Scan() espera uma linha chegar, e Text() devolve o que foi lido.
//
// Aqui, o gopherlings digita por você.
//
// Entrada do programa:
//   Ana
//   Recife
//
// Saída esperada:
//   Ana mora em Recife

package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	leitor := bufio.NewScanner(os.Stdin)

	leitor.Scan()
	nome := leitor.Text()
	leitor.Scan()
	cidade := leitor.Text()

	fmt.Println(nome, "mora em", cidade)
}
