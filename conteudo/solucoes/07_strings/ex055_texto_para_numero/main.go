// Exercício 55: De texto para número
//
// strconv.Atoi faz o contrário do Itoa: transforma um texto em número. Como o
// texto pode não ser um número, ele devolve duas coisas: o número e um erro.
//
// Quando deu tudo certo, o erro é nil, que quer dizer "nada".

package main

import (
	"strconv"

	"gopherlings/teste"
)

func main() {
	idade, err := strconv.Atoi("33")

	teste.Igual(idade, 33)
	teste.Igual(err, nil)

	_, err = strconv.Atoi("trinta")
	teste.Igual(err != nil, true)
}
