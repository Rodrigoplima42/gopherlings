// Exercício 43: Quantos valores quiser
//
// Com ... antes do tipo, a função aceita quantos valores você quiser, e eles
// chegam como uma lista. O fmt.Println é assim.
//
// Se você já tem uma lista, coloque ... depois dela para passar os itens um
// a um: funcao(lista...)

package main

import "gopherlings/teste"

func somar(numeros ...int) int {
	total := 0
	for _, n := range numeros {
		total += n
	}
	return total
}

func main() {
	teste.Igual(somar(1, 2, 3), 6)

	gastos := []int{50, 30, 20}
	teste.Igual(somar(gastos...), 100)
}
