// Exercício 13: Misturando tipos
//
// O Go nunca converte números sozinho, nem de int para float64. Quem mistura
// tipos precisa pedir a conversão, com o nome do tipo:
//
//   float64(quantidade)

package main

import "gopherlings/teste"

func main() {
	quantidade := 3
	preco := 2.5

	total := float64(quantidade) * preco

	teste.Igual(total, 7.5)
}
