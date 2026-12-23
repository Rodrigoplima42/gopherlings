// Exercício 70: Um map não tem ordem
//
// Ao percorrer um map, a ordem é sorteada a cada vez. Se ela importa, junte
// as chaves em um slice e ordene.

package main

import (
	"slices"

	"gopherlings/teste"
)

func nomes(idades map[string]int) []string {
	var lista []string
	for nome := range idades {
		lista = append(lista, nome)
	}
	slices.Sort(lista)
	return lista
}

func main() {
	idades := map[string]int{
		"Rui": 30, "Ana": 25, "Zeca": 41, "Bia": 19, "Nina": 33, "Caio": 28, "Lia": 52,
	}

	lista := nomes(idades)
	teste.Igual(slices.Contains(lista, "Zeca"), true)
	teste.Igual(lista, []string{"Ana", "Bia", "Caio", "Lia", "Nina", "Rui", "Zeca"})
}
