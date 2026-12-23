// Exercício 52: O tamanho de um texto
//
// len conta bytes, e não letras. As letras comuns ocupam 1 byte, mas ã, ç e é
// ocupam 2, e um emoji ocupa 4. Para contar letras de verdade, use
// utf8.RuneCountInString.

package main

import (
	"unicode/utf8"

	"gopherlings/teste"
)

func main() {
	fruta := "maçã"

	teste.Igual(len(fruta), 6)
	teste.Igual(utf8.RuneCountInString("pão"), 3)

	letras := utf8.RuneCountInString(fruta)

	teste.Igual(letras, 4)
}
