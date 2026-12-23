// Exercício 77: Métodos
//
// Um método é uma função ligada a um tipo. O valor vem antes do nome, entre
// parênteses:
//
//   func (c Circulo) Diametro() float64 {
//       return c.Raio * 2
//   }

package main

import "gopherlings/teste"

type Retangulo struct {
	Largura, Altura float64
}

func (r Retangulo) Area() float64 {
	return r.Largura * r.Altura
}

func main() {
	porta := Retangulo{Largura: 2, Altura: 3}

	teste.Igual(porta.Area(), 6)
}
