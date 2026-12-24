package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxErros        = 3
	maxLinhasSemFim = 8
	larguraBarra    = 30
)

func mostrarCabecalho(c *Curso, e *Exercicio) {
	feitos, total := c.TotalFeitos(), len(c.Exercicios)
	cheio := feitos * larguraBarra / total
	barra := verde(strings.Repeat("█", cheio)) + apagado(strings.Repeat("░", larguraBarra-cheio))
	fmt.Printf("%s  %s  %d/%d\n\n", negrito("GOPHERLINGS"), barra, feitos, total)
	fmt.Println(negrito(fmt.Sprintf("Exercício %d: %s", e.Numero, e.Titulo)))
	fmt.Println(ciano(caminho(e.Arquivo())))
	fmt.Println()
}

func mostrarResultado(r Resultado) {
	switch r.Situacao {
	case Passou:
		mostrarSaida(r.Saida)
		fmt.Println(verde(negrito("✓ Passou!")))
	case NaoCompila:
		fmt.Println(vermelho(negrito("✗ Ainda não compila")))
		mostrarErros(r.Erros)
	case Suspeito:
		fmt.Println(vermelho(negrito("✗ Compila, mas o go vet achou um engano")))
		mostrarErros(r.Erros)
	case Falhou:
		mostrarSaida(r.Saida)
		fmt.Println(vermelho(negrito("✗ Compila, mas ainda não está certo")))
	case Caiu:
		mostrarSaida(r.Saida)
		fmt.Println(vermelho(negrito("✗ Compila, mas um erro derrubou o programa")))
		mostrarErros(r.Erros)
	case SaidaDiferente:
		mostrarSaida(r.Saida)
		fmt.Println(vermelho(negrito("✗ Compila, mas a saída não é a esperada")))
		mostrarDiferenca(r.Esperada, r.Saida)
	case NaoTermina:
		linhas := strings.Split(r.Saida, "\n")
		mostrarSaida(strings.Join(linhas[:min(len(linhas), maxLinhasSemFim)], "\n"))
		fmt.Println(vermelho(negrito("✗ O programa não termina")))
	}
}

func mostrarErros(erros []Erro) {
	fmt.Println()
	for _, e := range erros[:min(len(erros), maxErros)] {
		if e.Linha == 0 {
			fmt.Printf("%s\n\n", e.Mensagem)
			continue
		}
		fmt.Println(vermelho(fmt.Sprintf("linha %d: ", e.Linha)) + e.Mensagem)
		margem := fmt.Sprintf("%5d | ", e.Linha)
		fmt.Println(apagado(margem) + strings.ReplaceAll(e.Trecho, "\t", " "))
		if e.Coluna > 0 {
			fmt.Println(strings.Repeat(" ", len(margem)+e.Coluna-1) + vermelho("^"))
		}
		fmt.Println()
	}
	if resto := len(erros) - maxErros; resto > 0 {
		fmt.Println(apagado(fmt.Sprintf(
			"... e mais %d erro(s). Comece pelo primeiro: os outros costumam ser consequência.", resto)))
	}
}

func mostrarSaida(saida string) {
	if strings.TrimSpace(saida) == "" {
		return
	}
	fmt.Println(apagado("Saída do programa:"))
	for linha := range strings.SplitSeq(saida, "\n") {
		switch {
		case strings.HasPrefix(linha, "✓"):
			fmt.Println(verde("  " + linha))
		case strings.HasPrefix(linha, "✗"):
			fmt.Println(vermelho("  " + linha))
		default:
			fmt.Println("  " + linha)
		}
	}
	fmt.Println()
}

func mostrarDiferenca(esperada, obtida string) {
	a, b := strings.Split(esperada, "\n"), strings.Split(obtida, "\n")
	if obtida == "" {
		b = nil
	}
	linha := func(linhas []string, i int) string {
		if i < len(linhas) {
			return `"` + linhas[i] + `"`
		}
		return "(nada)"
	}
	for i := range max(len(a), len(b)) {
		if linha(a, i) != linha(b, i) {
			fmt.Printf("  A primeira diferença está na linha %d da saída:\n", i+1)
			fmt.Printf("    esperado: %s\n    obtido:   %s\n", linha(a, i), linha(b, i))
			return
		}
	}
}

// mostrarDicas é o botão de dica: explica o erro atual e mostra as primeiras dicas do exercício.
func mostrarDicas(e *Exercicio, r Resultado, quantas int) {
	fmt.Println()
	if explicacao := explicar(r); explicacao != "" {
		fmt.Println(amarelo(negrito("O que esse erro quer dizer")))
		mostrarRecuado(explicacao)
	}
	dicas := e.Dicas()
	for i, dica := range dicas[:min(max(quantas, 0), len(dicas))] {
		fmt.Println(amarelo(negrito(fmt.Sprintf("Dica %d de %d", i+1, len(dicas)))))
		mostrarRecuado(dica)
	}
}

// mostrarTeoria é o botão de teoria: o que está por trás do exercício, sem entregar a resposta.
func mostrarTeoria(e *Exercicio) {
	titulo, texto, _ := strings.Cut(e.Teoria(), "\n")
	fmt.Println(amarelo(negrito("Teoria: " + titulo)))
	for linha := range strings.SplitSeq(texto, "\n") {
		// Os exemplos de código são as linhas recuadas.
		if strings.HasPrefix(linha, "    ") {
			linha = colorir(linha)
		}
		if linha != "" {
			linha = "  " + linha
		}
		fmt.Println(linha)
	}
}

func mostrarRecuado(texto string) {
	for linha := range strings.SplitSeq(texto, "\n") {
		fmt.Println("  " + linha)
	}
	fmt.Println()
}

func mostrarSolucao(e *Exercicio) {
	fmt.Println(apagado("Compare com uma solução possível: " + caminho(e.Solucao())))
}

// mostrarMapa usa uma linha por tópico, para caber na tela.
func mostrarMapa(c *Curso, atual *Exercicio) {
	fmt.Println(negrito(fmt.Sprintf("Progresso: %d/%d", c.TotalFeitos(), len(c.Exercicios))))
	fmt.Println()
	for _, topico := range c.PorTopico() {
		marcas := ""
		for _, e := range topico {
			if e == atual {
				marcas += amarelo("▶")
			} else {
				marcas += marca(c, e)
			}
		}
		primeiro, ultimo := topico[0], topico[len(topico)-1]
		fmt.Printf("  %-18s %3d a %-3d  %s\n", primeiro.Topico, primeiro.Numero, ultimo.Numero, marcas)
	}
	fmt.Println()
}

func mostrarLista(c *Curso) {
	for _, topico := range c.PorTopico() {
		fmt.Println(negrito(topico[0].Topico))
		for _, e := range topico {
			fmt.Printf("  %s %3d  %s\n", marca(c, e), e.Numero, e.Titulo)
		}
	}
	fmt.Printf("\nFeitos: %d/%d\n", c.TotalFeitos(), len(c.Exercicios))
}

func marca(c *Curso, e *Exercicio) string {
	if c.Feito(e) {
		return verde("✓")
	}
	return apagado("·")
}

func mostrarFim() {
	fmt.Println(verde(negrito("Você terminou todos os exercícios. Parabéns!")))
}

// caminho é relativo à pasta atual, se o arquivo estiver dentro dela.
func caminho(arquivo string) string {
	atual, err := os.Getwd()
	if err != nil {
		return arquivo
	}
	relativo, err := filepath.Rel(atual, arquivo)
	if err != nil || strings.HasPrefix(relativo, "..") {
		return arquivo
	}
	return relativo
}
