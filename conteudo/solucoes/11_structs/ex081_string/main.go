// Exercício 81: Como um valor aparece
//
// Se um tipo tem o método String() string, o fmt o usa para mostrar o valor.
// Sem ele, a struct aparece crua: {19 30}.
//
// Saída esperada:
//   A aula começa às 19h30

package main

import "fmt"

type Horario struct {
	Hora, Minuto int
}

func (h Horario) String() string {
	return fmt.Sprintf("%dh%02d", h.Hora, h.Minuto)
}

func main() {
	inicio := Horario{19, 30}
	fmt.Println("A aula começa às", inicio)
}
