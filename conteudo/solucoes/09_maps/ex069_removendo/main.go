// Exercício 69: Removendo do map
//
// delete(mapa, chave) tira uma chave do map. Se ela não existir, não acontece
// nada. Guardar o valor zero não é o mesmo que remover.

package main

import "gopherlings/teste"

func main() {
	presentes := map[string]bool{"Ana": true, "Bia": true, "Caio": true}

	// O Caio foi embora.
	delete(presentes, "Caio")

	teste.Igual(len(presentes), 2)
	teste.Igual(presentes["Caio"], false)
}
