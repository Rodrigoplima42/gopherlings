package main

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"runtime"
	"strings"
	"sync"
)

const minimoDicas = 2

// validar é para quem mexe no conteúdo: confere se todo original falha, toda solução passa e há
// dicas, teoria e explicações.
func validar(exercicios []*Exercicio, x *Executor) bool {
	problemas := make([][]string, len(exercicios))
	vagas := make(chan struct{}, max(1, runtime.NumCPU()/2)) // cada compilação já usa mais de um núcleo
	var espera sync.WaitGroup
	for i, e := range exercicios {
		espera.Go(func() {
			vagas <- struct{}{}
			defer func() { <-vagas }()
			problemas[i] = conferir(e, x)
		})
	}
	espera.Wait()

	total := 0
	for i, e := range exercicios {
		for _, p := range problemas[i] {
			fmt.Printf("✗ %s: %s\n", e.Nome, p)
			total++
		}
	}
	fmt.Printf("%d exercícios conferidos, %d problema(s).\n", len(exercicios), total)
	return total == 0
}

func conferir(e *Exercicio, x *Executor) (problemas []string) {
	original, err := x.Avaliar(e, e.Original())
	switch {
	case err != nil:
		return []string{err.Error()}
	case original.Situacao == Passou:
		problemas = append(problemas, "o original já passa sem o aluno fazer nada")
	case len(original.Erros) > 0 && explicar(original) == "":
		problemas = append(problemas, "falta explicar: "+resumir(original))
	case original.Situacao == NaoCompila && original.Erros[0].Linha == 0:
		problemas = append(problemas, "o erro não aponta uma linha: "+resumir(original))
	}

	solucao, err := x.Avaliar(e, e.Solucao())
	if err != nil {
		return append(problemas, err.Error())
	}
	if solucao.Situacao != Passou {
		problemas = append(problemas, "a solução não passa: "+resumir(solucao))
	} else if codigo, err := os.ReadFile(e.Solucao()); err != nil {
		problemas = append(problemas, err.Error())
	} else if formatado, _ := format.Source(codigo); !bytes.Equal(codigo, formatado) {
		problemas = append(problemas, "a solução não está no formato do gofmt")
	}
	if len(e.Dicas()) < minimoDicas {
		problemas = append(problemas, fmt.Sprintf("tem menos de %d dicas", minimoDicas))
	}
	if e.Teoria() == "" {
		problemas = append(problemas, "falta a teoria")
	}
	return problemas
}

// resumir diz em uma linha só o motivo de o exercício não ter passado.
func resumir(r Resultado) string {
	if len(r.Erros) > 0 {
		return fmt.Sprintf("linha %d: %s", r.Erros[0].Linha, r.Erros[0].Mensagem)
	}
	if r.Situacao == NaoTermina {
		return "não termina"
	}
	return "saída: " + strings.ReplaceAll(r.Saida, "\n", " ")
}
