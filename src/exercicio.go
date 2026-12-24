package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Exercicio é um exercício do curso. O original, a solução, as dicas e a teoria ficam em conteudo/ e
// nunca mudam; o aluno edita a cópia que está em exercicios/.
type Exercicio struct {
	raiz   string
	Topico string // 06_funcoes
	Nome   string // ex040_argumentos
	Numero int    // 40
	Titulo string
	fonte  []string // as linhas do original
}

func lerExercicio(raiz, topico, nome string) (*Exercicio, error) {
	e := &Exercicio{raiz: raiz, Topico: topico, Nome: nome}
	var err error
	if e.Numero, err = strconv.Atoi(nome[2:5]); err != nil {
		return nil, err
	}
	conteudo, err := os.ReadFile(e.Original())
	if err != nil {
		return nil, err
	}
	e.fonte = strings.Split(string(conteudo), "\n")
	// A primeira linha é sempre "// Exercício 40: Título".
	_, titulo, _ := strings.Cut(e.fonte[0], ":")
	e.Titulo = strings.TrimSpace(titulo)
	return e, nil
}

func (e *Exercicio) Arquivo() string {
	return filepath.Join(e.raiz, "exercicios", e.Topico, e.Nome, "main.go")
}

func (e *Exercicio) Original() string {
	return filepath.Join(e.raiz, "conteudo", "originais", e.Topico, e.Nome, "main.go")
}

func (e *Exercicio) Solucao() string {
	return filepath.Join(e.raiz, "conteudo", "solucoes", e.Topico, e.Nome, "main.go")
}

// Dicas vão da mais leve para a mais direta. No arquivo, são separadas por uma linha com "~".
func (e *Exercicio) Dicas() []string {
	conteudo, err := os.ReadFile(filepath.Join(e.raiz, "conteudo", "dicas", e.Topico, e.Nome+".txt"))
	if err != nil {
		return nil
	}
	return strings.Split(strings.TrimSpace(string(conteudo)), "\n~\n")
}

// Teoria é o que está por trás do exercício. A primeira linha é o título. Vazia se não houver.
func (e *Exercicio) Teoria() string {
	conteudo, err := os.ReadFile(filepath.Join(e.raiz, "conteudo", "teoria", e.Topico, e.Nome+".txt"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(conteudo))
}

// Entrada é o que o programa recebe como se fosse digitado.
func (e *Exercicio) Entrada() string {
	entrada, _ := e.bloco("// Entrada do programa:")
	return entrada
}

// SaidaEsperada fica nos comentários do cabeçalho, para o aluno também poder ver.
func (e *Exercicio) SaidaEsperada() (saida string, existe bool) {
	return e.bloco("// Saída esperada:")
}

func (e *Exercicio) bloco(marca string) (texto string, existe bool) {
	for _, linha := range e.fonte {
		if !existe {
			existe = linha == marca
			continue
		}
		conteudo, continua := strings.CutPrefix(linha, "//   ")
		if !continua {
			break
		}
		texto += conteudo + "\n"
	}
	return texto, existe
}
