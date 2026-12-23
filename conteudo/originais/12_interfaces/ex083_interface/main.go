// Exercício 83: Interfaces
//
// Uma interface é uma lista de métodos. Qualquer tipo que tenha todos eles
// serve, sem precisar avisar: basta ter os métodos com os mesmos nomes,
// parâmetros e retornos.

package main

import "gopherlings/teste"

type Forma interface {
	Area() float64
}

type Quadrado struct {
	Lado float64
}

func (q Quadrado) CalcularArea() float64 {
	return q.Lado * q.Lado
}

func main() {
	var f Forma = Quadrado{Lado: 3}

	teste.Igual(f.Area(), 9)
}
