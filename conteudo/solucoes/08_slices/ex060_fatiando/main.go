// Exercício 60: Fatias de um slice
//
// lista[a:b] pega da posição a até antes da b, como nos textos.

package main

import "gopherlings/teste"

func main() {
	podio := []string{"Lia", "Rui", "Zeca", "Téo", "Nina"}

	tresPrimeiros := podio[:3]
	resto := podio[3:]

	teste.Igual(tresPrimeiros, []string{"Lia", "Rui", "Zeca"})
	teste.Igual(resto, []string{"Téo", "Nina"})
}
