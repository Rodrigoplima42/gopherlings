package main

import (
	"regexp"
	"strings"
	"unicode"
)

// Um comentário, um texto entre aspas, ou uma palavra ou número.
var pedacoDeCodigo = regexp.MustCompile(
	`//.*|/\*.*?\*/|"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|` + "`[^`]*`" + `|\w+(?:\.\d+)?`)

var (
	nomeDeErro    = regexp.MustCompile(`^Err[A-Z]`) // ErrSemSaldo
	antesDeUmNome = regexp.MustCompile(`(?:\.|func )$`)
	// O que vem depois de uma função ou de um campo, e não de um tipo: "Area()", "Nome: " e "Nome string".
	depoisDeUmNome = regexp.MustCompile(`^(?: *[(:]| +[\w*\[])`)
)

var (
	palavrasDaLinguagem = conjunto(`break case chan const continue default defer else fallthrough false for
		func go goto if import interface iota map nil package range return select struct switch true type var`)
	tiposProntos = conjunto(`any bool byte comparable complex64 complex128 error float32 float64 int int8 int16
		int32 int64 rune string uint uint8 uint16 uint32 uint64 uintptr`)
)

func conjunto(palavras string) map[string]bool {
	c := make(map[string]bool)
	for _, p := range strings.Fields(palavras) {
		c[p] = true
	}
	return c
}

// colorir colore uma linha dos exemplos da teoria, como um editor faria.
func colorir(linha string) string {
	var colorida strings.Builder
	fim := 0
	for _, onde := range pedacoDeCodigo.FindAllStringIndex(linha, -1) {
		antes, pedaco, depois := linha[:onde[0]], linha[onde[0]:onde[1]], linha[onde[1]:]
		colorida.WriteString(linha[fim:onde[0]])
		fim = onde[1]
		switch {
		case strings.HasPrefix(pedaco, "/"):
			pedaco = verde(pedaco)
		case strings.ContainsAny(pedaco[:1], "\"'`0123456789"):
			pedaco = amarelo(pedaco)
		case palavrasDaLinguagem[pedaco]:
			pedaco = magenta(pedaco)
		case tiposProntos[pedaco], pareceTipo(antes, pedaco, depois):
			pedaco = ciano(pedaco)
		}
		colorida.WriteString(pedaco)
	}
	return colorida.String() + linha[fim:]
}

// pareceTipo tenta separar os tipos dos outros nomes com maiúscula: as funções, os campos e os erros.
func pareceTipo(antes, nome, depois string) bool {
	if strings.HasSuffix(antes, "type ") || nome == "T" {
		return true
	}
	return unicode.IsUpper(rune(nome[0])) && !nomeDeErro.MatchString(nome) &&
		!antesDeUmNome.MatchString(antes) && !depoisDeUmNome.MatchString(depois)
}
