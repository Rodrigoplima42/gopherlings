// Exercício 7: Variável sem uso
//
// Assim como um import, uma variável criada e nunca usada é erro. Quase
// sempre é sinal de um engano, e aqui é: olhe bem o que está sendo impresso.
//
// Saída esperada:
//   Preço com desconto: 80

package main

import "fmt"

func main() {
	preco := 100
	comDesconto := preco - 20

	fmt.Println("Preço com desconto:", comDesconto)
}
