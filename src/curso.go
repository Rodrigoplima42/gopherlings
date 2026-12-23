package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Curso é a lista de exercícios e o progresso do aluno.
type Curso struct {
	Exercicios []*Exercicio
	progresso  string // o arquivo
	feitos     map[string]bool
}

func abrirCurso(raiz string) (*Curso, error) {
	c := &Curso{progresso: filepath.Join(raiz, ".progresso"), feitos: map[string]bool{}}
	// O Glob já devolve em ordem alfabética, que é a ordem do curso.
	originais, _ := filepath.Glob(filepath.Join(raiz, "conteudo", "originais", "*", "ex*", "main.go"))
	if len(originais) == 0 {
		return nil, fmt.Errorf("não achei os exercícios em %s", filepath.Join(raiz, "conteudo"))
	}
	for _, original := range originais {
		pasta := filepath.Dir(original)
		e, err := lerExercicio(raiz, filepath.Base(filepath.Dir(pasta)), filepath.Base(pasta))
		if err != nil {
			return nil, err
		}
		c.Exercicios = append(c.Exercicios, e)
	}
	salvo, err := os.ReadFile(c.progresso)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	for _, nome := range strings.Fields(string(salvo)) {
		c.feitos[nome] = true
	}
	return c, nil
}

func (c *Curso) Feito(e *Exercicio) bool { return c.feitos[e.Nome] }

func (c *Curso) TotalFeitos() int {
	total := 0
	for _, e := range c.Exercicios {
		if c.Feito(e) {
			total++
		}
	}
	return total
}

// PorTopico agrupa os exercícios, na ordem do curso.
func (c *Curso) PorTopico() [][]*Exercicio {
	var topicos [][]*Exercicio
	for _, e := range c.Exercicios {
		ultimo := len(topicos) - 1
		if ultimo < 0 || topicos[ultimo][0].Topico != e.Topico {
			topicos = append(topicos, []*Exercicio{e})
			continue
		}
		topicos[ultimo] = append(topicos[ultimo], e)
	}
	return topicos
}

// PorNumero devolve nil se o exercício não existe.
func (c *Curso) PorNumero(numero int) *Exercicio {
	return c.primeiro(func(e *Exercicio) bool { return e.Numero == numero })
}

// PrimeiroPendente devolve nil se está tudo feito.
func (c *Curso) PrimeiroPendente() *Exercicio {
	return c.primeiro(func(e *Exercicio) bool { return !c.Feito(e) })
}

// ProximoPendente é o próximo depois do atual; se não houver, volta aos que foram pulados.
func (c *Curso) ProximoPendente(atual *Exercicio) *Exercicio {
	proximo := c.primeiro(func(e *Exercicio) bool { return e.Numero > atual.Numero && !c.Feito(e) })
	if proximo == nil {
		return c.PrimeiroPendente()
	}
	return proximo
}

func (c *Curso) primeiro(serve func(*Exercicio) bool) *Exercicio {
	if i := slices.IndexFunc(c.Exercicios, serve); i >= 0 {
		return c.Exercicios[i]
	}
	return nil
}

// PrepararExercicios cria em exercicios/ as cópias que ainda não existem, sem tocar nas que o aluno
// já editou.
func (c *Curso) PrepararExercicios() error {
	for _, e := range c.Exercicios {
		if err := c.GarantirArquivo(e); err != nil {
			return err
		}
	}
	return nil
}

func (c *Curso) GarantirArquivo(e *Exercicio) error {
	if _, err := os.Stat(e.Arquivo()); os.IsNotExist(err) {
		return copiarOriginal(e)
	}
	return nil
}

func (c *Curso) MarcarFeito(e *Exercicio) error {
	if c.feitos[e.Nome] {
		return nil
	}
	c.feitos[e.Nome] = true
	return c.salvar()
}

func (c *Curso) Recomecar(e *Exercicio) error {
	if err := copiarOriginal(e); err != nil {
		return err
	}
	delete(c.feitos, e.Nome)
	return c.salvar()
}

func (c *Curso) RecomecarTudo() error {
	for _, e := range c.Exercicios {
		if err := copiarOriginal(e); err != nil {
			return err
		}
	}
	clear(c.feitos)
	return c.salvar()
}

func copiarOriginal(e *Exercicio) error {
	if err := os.MkdirAll(filepath.Dir(e.Arquivo()), 0o755); err != nil {
		return err
	}
	return os.WriteFile(e.Arquivo(), []byte(strings.Join(e.fonte, "\n")), 0o644)
}

func (c *Curso) salvar() error {
	var texto strings.Builder
	for _, e := range c.Exercicios {
		if c.Feito(e) {
			texto.WriteString(e.Nome + "\n")
		}
	}
	return os.WriteFile(c.progresso, []byte(texto.String()), 0o644)
}
