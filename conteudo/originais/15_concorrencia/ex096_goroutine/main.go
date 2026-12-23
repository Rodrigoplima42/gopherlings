// Exercício 96: Ao mesmo tempo
//
// Com go na frente, uma função roda ao mesmo tempo que o resto: é uma
// goroutine. A main não espera por ela e, quando a main acaba, tudo acaba.
//
// O sync.WaitGroup resolve: espera.Go(funcao) começa uma goroutine e a
// conta, e espera.Wait() para até todas terminarem.

package main

import (
	"sync"
	"time"

	"gopherlings/teste"
)

func main() {
	var espera sync.WaitGroup
	resultados := make([]int, 3)

	for i := range 3 {
		espera.Go(func() {
			time.Sleep(10 * time.Millisecond) // um trabalho demorado
			resultados[i] = i * 10
		})
	}
	// TODO: espere todas terminarem

	teste.Igual(resultados, []int{0, 10, 20})
}
