// Exercício 17: Divisão entre inteiros
//
// Entre dois inteiros, a divisão joga fora as casas decimais: 7 / 2 dá 3.
// Para ter o resultado exato, converta os dois para float64 antes de dividir.

package main

import "gopherlings/teste"

func main() {
	pizzas, pessoas := 7, 2

	porPessoa := float64(pizzas) / float64(pessoas)

	teste.Igual(porPessoa, 3.5)
}
