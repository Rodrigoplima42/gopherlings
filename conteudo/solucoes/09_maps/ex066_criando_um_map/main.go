// Exercício 66: Map: de uma chave a um valor
//
// Um map liga chaves a valores, como um dicionário. Só com var ele não é
// criado: vale nil, e guardar algo nele derruba o programa. Crie com make ou
// já com valores:
//
//   make(map[string]int)
//   map[string]int{"a": 1}

package main

import "gopherlings/teste"

func main() {
	estoque := make(map[string]int)
	estoque["caneta"] = 12
	estoque["lápis"] = 30

	teste.Igual(estoque["lápis"], 30)
	teste.Igual(len(estoque), 2)
}
