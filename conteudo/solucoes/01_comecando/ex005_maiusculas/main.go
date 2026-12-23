// Exercício 5: Maiúsculas importam
//
// Em Go, a primeira letra do nome diz quem pode usá-lo. Com maiúscula, ele
// pode ser usado por outros pacotes. Com minúscula, só dentro do próprio.
// Por isso tudo o que você usa do fmt começa com maiúscula.
//
// O Print imprime sem pular linha no fim. O Println pula.
//
// Saída esperada:
//   Go é legal

package main

import "fmt"

func main() {
	fmt.Print("Go é ")
	fmt.Println("legal")
}
