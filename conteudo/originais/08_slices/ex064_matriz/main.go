// Exercício 64: Uma tabela
//
// Um slice de slices é uma tabela: tabela[linha][coluna].
//
// O make de fora só cria as linhas, e cada uma começa vazia, sem coluna
// nenhuma. É preciso criar as colunas de cada linha.

package main

import "gopherlings/teste"

func main() {
	tabela := make([][]int, 2)
	for i := range tabela {
		// TODO: crie as 3 colunas desta linha
		for j := range 3 {
			tabela[i][j] = i + j
		}
	}

	teste.Igual(tabela, [][]int{{0, 1, 2}, {1, 2, 3}})
}
