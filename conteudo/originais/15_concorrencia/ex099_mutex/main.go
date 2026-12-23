// Exercício 99: Um de cada vez
//
// Se várias goroutines mudam a mesma variável ao mesmo tempo, uma atropela a
// outra. O sync.Mutex deixa entrar uma de cada vez: Lock() tranca, e
// Unlock() destranca.
//
// O costume é adiar o Unlock logo depois do Lock, para nunca esquecê-lo.

package main

import (
	"sync"
	"time"

	"gopherlings/teste"
)

type Placar struct {
	trava  sync.Mutex
	pontos int
}

func (p *Placar) Marcar() {
	// TODO: tranque a trava e adie o destrancar
	atual := p.pontos
	time.Sleep(time.Millisecond) // tempo de sobra para outra se intrometer
	p.pontos = atual + 1
}

func main() {
	var placar Placar
	var espera sync.WaitGroup
	for range 50 {
		espera.Go(placar.Marcar)
	}
	espera.Wait()

	teste.Igual(placar.pontos, 50)
}
