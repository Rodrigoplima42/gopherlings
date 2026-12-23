// Exercício 44: Função também é valor
//
// Uma função pode ser guardada em uma variável ou passada para outra função.
// O tipo dela descreve o que entra e o que sai: func(int) int.
//
// Para passar a função em si, escreva só o nome. Com parênteses, você a
// estaria chamando.

package main

import "gopherlings/teste"

func triplo(n int) int {
	return n * 3
}

func aplicar(numeros []int, f func(int) int) []int {
	var novos []int
	for _, n := range numeros {
		novos = append(novos, f(n))
	}
	return novos
}

func main() {
	resultado := aplicar([]int{1, 2, 3}, triplo())

	teste.Igual(resultado, []int{3, 6, 9})
}
