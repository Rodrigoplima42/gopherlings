// Exercício 12: Tamanho dos inteiros
//
// Além do int, há inteiros de tamanho certo. Quanto menos espaço, menor o
// maior número que cabe:
//
//   int8   de -128 a 127
//   int16  de -32768 a 32767
//   int32  até uns 2 bilhões
//   int64  até uns 9 quintilhões
//
// No dia a dia, use int. Os outros são para quando o espaço importa.

package main

import "gopherlings/teste"

func main() {
	var pessoas int16 = 200

	teste.Igual(pessoas, 200)
}
