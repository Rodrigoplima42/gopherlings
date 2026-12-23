// Exercício 100: Desafio final: gastos do mês
//
// Último exercício! Ele junta structs, métodos, slices, maps e erros.
// Complete os cinco TODOs. O teste para no primeiro erro, então siga a ordem
// deles.

package main

import (
	"errors"
	"slices"

	"gopherlings/teste"
)

var ErrValorInvalido = errors.New("valor inválido")

type Gasto struct {
	Descricao string
	Categoria string
	Valor     float64
}

type Orcamento struct {
	limite float64
	gastos []Gasto
}

func (o *Orcamento) Registrar(g Gasto) error {
	if g.Valor <= 0 {
		return ErrValorInvalido
	}
	o.gastos = append(o.gastos, g)
	return nil
}

func (o *Orcamento) Total() float64 {
	total := 0.0
	for _, g := range o.gastos {
		total += g.Valor
	}
	return total
}

func (o *Orcamento) Restante() float64 {
	return o.limite - o.Total()
}

// PorCategoria devolve a soma dos gastos de cada categoria.
func (o *Orcamento) PorCategoria() map[string]float64 {
	somas := make(map[string]float64)
	for _, g := range o.gastos {
		somas[g.Categoria] += g.Valor
	}
	return somas
}

// MaioresQue devolve, em ordem alfabética, a descrição dos gastos acima do valor.
func (o *Orcamento) MaioresQue(valor float64) []string {
	var descricoes []string
	for _, g := range o.gastos {
		if g.Valor > valor {
			descricoes = append(descricoes, g.Descricao)
		}
	}
	slices.Sort(descricoes)
	return descricoes
}

func main() {
	mes := Orcamento{limite: 500}
	teste.Igual(mes.Registrar(Gasto{"padaria", "comida", 39.5}), nil)
	teste.Igual(mes.Registrar(Gasto{"mercado", "comida", 210.5}), nil)
	teste.Igual(mes.Registrar(Gasto{"ônibus", "transporte", 80}), nil)
	teste.Igual(mes.Registrar(Gasto{"engano", "comida", -10}), ErrValorInvalido)

	teste.Igual(mes.Total(), 330)
	teste.Igual(mes.Restante(), 170)
	teste.Igual(mes.PorCategoria(), map[string]float64{"comida": 250, "transporte": 80})
	teste.Igual(mes.MaioresQue(50), []string{"mercado", "ônibus"})
	teste.Igual(slices.Contains(mes.MaioresQue(50), "padaria"), false)
}
