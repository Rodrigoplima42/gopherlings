// Exercício 94: Deixando para o final
//
// defer adia uma chamada para quando a função terminar, aconteça o que
// acontecer. É usado para fechar arquivos e conexões. Com vários, o último
// adiado roda primeiro.
//
// Saída esperada:
//   Abrindo o arquivo
//   Lendo o arquivo
//   Fechando o arquivo

package main

import "fmt"

func main() {
	fmt.Println("Abrindo o arquivo")
	defer fmt.Println("Fechando o arquivo")

	fmt.Println("Lendo o arquivo")
}
