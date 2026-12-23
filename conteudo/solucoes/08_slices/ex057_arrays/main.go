// Exercício 57: Arrays
//
// Um array guarda uma quantidade fixa de valores do mesmo tipo. O tamanho faz
// parte do tipo: [3]string guarda três textos.
//
// As posições começam em 0, então a última é o tamanho menos 1.

package main

import "gopherlings/teste"

func main() {
	cores := [3]string{"azul", "verde", "rosa"}

	ultima := cores[2]

	teste.Igual(ultima, "rosa")
	teste.Igual(len(cores), 3)
}
