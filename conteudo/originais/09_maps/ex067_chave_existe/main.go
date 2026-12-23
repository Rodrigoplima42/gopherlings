// Exercício 67: A chave está lá?
//
// Pedir uma chave que não existe não dá erro: vem o valor zero. Para saber a
// diferença entre "vale 0" e "não está lá", peça um segundo valor, um bool:
//
//   valor, existe := mapa[chave]

package main

import "gopherlings/teste"

func situacao(estoque map[string]int, produto string) string {
	quantidade := estoque[produto]
	existe := quantidade > 0
	if !existe {
		return "não vendemos"
	}
	if quantidade == 0 {
		return "esgotado"
	}
	return "disponível"
}

func main() {
	estoque := map[string]int{"caneta": 12, "borracha": 0}

	teste.Igual(situacao(estoque, "caneta"), "disponível")
	teste.Igual(situacao(estoque, "borracha"), "esgotado")
	teste.Igual(situacao(estoque, "carro"), "não vendemos")
}
