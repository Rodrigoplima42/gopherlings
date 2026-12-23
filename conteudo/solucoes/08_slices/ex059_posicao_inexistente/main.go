// Exercício 59: Uma posição que não existe
//
// Com slices, o Go só descobre uma posição errada com o programa rodando, e
// aí ele cai. A queda se chama panic.
//
// O último item fica em len(lista)-1.

package main

import "gopherlings/teste"

func ultimo(lista []string) string {
	return lista[len(lista)-1]
}

func main() {
	fila := []string{"Ana", "Bia", "Caio"}

	teste.Igual(ultimo(fila), "Caio")
}
