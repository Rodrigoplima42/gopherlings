// Exercício 40: A quantidade certa
//
// Quem chama precisa passar exatamente o que a função pede: a mesma
// quantidade, na mesma ordem e com os mesmos tipos.

package main

import "gopherlings/teste"

func area(largura, altura float64) float64 {
	return largura * altura
}

func main() {
	sala := area(4, 5)

	teste.Igual(sala, 20)
}
