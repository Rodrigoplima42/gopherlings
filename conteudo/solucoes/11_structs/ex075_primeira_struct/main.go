// Exercício 75: Juntando dados
//
// Uma struct junta vários valores em um só, cada um em um campo com nome:
//
//   type Livro struct {
//       Titulo  string
//       Paginas int
//   }

package main

import "gopherlings/teste"

type Livro struct {
	Titulo  string
	Paginas int
}

func main() {
	livro := Livro{Titulo: "Dom Casmurro", Paginas: 256}

	teste.Igual(livro.Titulo, "Dom Casmurro")
	teste.Igual(livro.Paginas, 256)
}
