// Exercício 41: Devolvendo dois valores
//
// Uma função pode devolver mais de um valor. Quem chama precisa receber
// todos:
//
//   a, b := funcao()

package main

import "gopherlings/teste"

func dividir(total, partes int) (int, int) {
	return total / partes, total % partes
}

func main() {
	quociente, resto := dividir(17, 5)

	teste.Igual(quociente, 3)
	teste.Igual(resto, 2)
}
