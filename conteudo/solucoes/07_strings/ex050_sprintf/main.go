// Exercício 50: Formatando números
//
// O Sprintf é como o Printf, mas devolve o texto em vez de imprimir. Entre o
// % e a letra dá para dizer como o número aparece:
//
//   %.2f  duas casas decimais       3.50
//   %04d  zeros na frente até 4     0042

package main

import (
	"fmt"

	"gopherlings/teste"
)

func main() {
	preco := 1234.5
	codigo := 42

	etiqueta := fmt.Sprintf("R$ %.2f", preco)
	barras := fmt.Sprintf("nº %04d", codigo)

	teste.Igual(etiqueta, "R$ 1234.50")
	teste.Igual(barras, "nº 0042")
}
