package main

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	intervalo   = 200 * time.Millisecond
	estabilizar = 40 * time.Millisecond
)

// interativo observa o arquivo do exercício atual, reavalia a cada vez que é salvo e responde às
// teclas.
type interativo struct {
	curso    *Curso
	executor *Executor
	terminal *Terminal

	atual               *Exercicio
	resultado           Resultado
	conteudo            []byte
	dicasVisiveis       int
	confirmandoRecomeco bool
	naTeoria            bool
	aviso               string
}

func (m *interativo) Rodar(inicial *Exercicio) error {
	if err := m.irPara(inicial); err != nil {
		return err
	}
	for {
		tecla, veio := m.terminal.TeclaAte(intervalo)
		sair, err := false, error(nil)
		if veio {
			sair, err = m.tratar(unicode.ToLower(tecla))
		} else if m.arquivoMudou() {
			err = m.avaliar()
		}
		if sair || err != nil {
			return err
		}
	}
}

func (m *interativo) tratar(tecla rune) (sair bool, err error) {
	confirmou := m.confirmandoRecomeco && tecla == 'r'
	estavaNaTeoria := m.naTeoria
	m.naTeoria = false
	if tecla != teclaEnter {
		m.confirmandoRecomeco = false
		m.aviso = ""
	}
	switch tecla {
	case 'd':
		if m.dicasVisiveis == len(m.atual.Dicas()) {
			m.aviso = "Essas são todas as dicas deste exercício."
		} else {
			m.dicasVisiveis++
		}
		m.desenhar()
	case 'e':
		m.naTeoria = !estavaNaTeoria
		m.desenhar()
	case 'n':
		if m.resultado.Situacao == Passou {
			return m.avancar()
		}
		m.aviso = "Este ainda não passou. Para deixar para depois, aperte p."
		m.desenhar()
	case 'p':
		return m.avancar()
	case 'l':
		return false, m.escolherNoMapa()
	case 'r':
		if confirmou {
			if err := m.curso.Recomecar(m.atual); err != nil {
				return false, err
			}
			return false, m.irPara(m.atual)
		}
		m.confirmandoRecomeco = true
		m.aviso = "Isso apaga o que você escreveu neste exercício. Aperte r de novo para confirmar."
		m.desenhar()
	case 't':
		return false, m.confirmarRecomecoDeTudo()
	case 's', 'q', teclaFim:
		return true, nil
	default:
		m.naTeoria = estavaNaTeoria // a tela continua como está
	}
	return false, nil
}

func (m *interativo) avancar() (sair bool, err error) {
	proximo := m.curso.ProximoPendente(m.atual)
	if proximo == nil {
		fmt.Println()
		mostrarFim()
		return true, nil
	}
	return false, m.irPara(proximo)
}

func (m *interativo) irPara(e *Exercicio) error {
	m.atual = e
	m.dicasVisiveis = 0
	return m.avaliar()
}

func (m *interativo) avaliar() error {
	m.aviso = ""
	m.confirmandoRecomeco = false
	m.naTeoria = false
	m.terminal.Limpar()
	mostrarCabecalho(m.curso, m.atual)
	fmt.Println(apagado("Compilando..."))

	err := m.curso.GarantirArquivo(m.atual)
	if err != nil {
		return err
	}
	if m.conteudo, err = os.ReadFile(m.atual.Arquivo()); err != nil {
		return err
	}
	if m.resultado, err = m.executor.Avaliar(m.atual, m.atual.Arquivo()); err != nil {
		return err
	}
	if m.resultado.Situacao == Passou {
		if err := m.curso.MarcarFeito(m.atual); err != nil {
			return err
		}
	}
	m.desenhar()
	return nil
}

func (m *interativo) desenhar() {
	m.terminal.Limpar()
	mostrarCabecalho(m.curso, m.atual)
	if m.naTeoria {
		mostrarTeoria(m.atual)
	} else {
		mostrarResultado(m.resultado)
		if m.resultado.Situacao == Passou {
			mostrarSolucao(m.atual)
		}
		if m.dicasVisiveis > 0 {
			mostrarDicas(m.atual, m.resultado, m.dicasVisiveis)
		}
	}
	if m.aviso != "" {
		fmt.Printf("\n%s\n", amarelo(m.aviso))
	}
	fmt.Printf("\n%s\n", m.botoes())
}

// botoes ocupa duas linhas, para caber em 80 colunas: a do exercício e a do curso.
func (m *interativo) botoes() string {
	dica, teoria, seguir := "[d] dica", "[e] teoria", "[p] pular"
	if m.dicasVisiveis > 0 {
		dica = "[d] mais dica"
	}
	if m.naTeoria {
		teoria = "[e] voltar"
	}
	if m.resultado.Situacao == Passou {
		seguir = "[n] próximo"
	}
	linhas := emLinha(dica, teoria, seguir) + "\n" +
		emLinha("[l] lista", "[r] recomeçar", "[t] resetar tudo", "[s] sair")
	if !m.terminal.TeclaDireta {
		linhas += apagado("(tecla + Enter)")
	}
	return linhas
}

func emLinha(botoes ...string) string {
	linha := ""
	for _, botao := range botoes {
		linha += negrito(botao[:3]) + botao[3:] + "  "
	}
	return linha
}

func (m *interativo) escolherNoMapa() error {
	m.terminal.Limpar()
	mostrarMapa(m.curso, m.atual)
	fmt.Print("Número do exercício + Enter para ir, ou só Enter para voltar: ")

	digitado := m.digitar(3, unicode.IsDigit)
	numero, err := strconv.Atoi(digitado)
	if err == nil {
		if destino := m.curso.PorNumero(numero); destino != nil {
			return m.irPara(destino)
		}
		m.aviso = "Não existe o exercício " + digitado + "."
	}
	m.desenhar()
	return nil
}

// confirmarRecomecoDeTudo pede a palavra inteira, e não só uma tecla, porque apaga o trabalho do
// curso todo.
func (m *interativo) confirmarRecomecoDeTudo() error {
	m.terminal.Limpar()
	mostrarMapa(m.curso, m.atual)
	fmt.Println(amarelo("Isso apaga o que você escreveu em TODOS os exercícios e volta ao primeiro."))
	fmt.Println(amarelo("Não dá para desfazer."))
	fmt.Print("\nDigite sim + Enter para confirmar, ou só Enter para voltar: ")

	if !strings.EqualFold(m.digitar(3, unicode.IsLetter), "sim") {
		m.desenhar()
		return nil
	}
	if err := m.curso.RecomecarTudo(); err != nil {
		return err
	}
	return m.irPara(m.curso.Exercicios[0])
}

// digitar devolve o que foi digitado até o Enter, só com as teclas aceitas, ou "" se a pessoa
// desistiu com Esc.
func (m *interativo) digitar(limite int, aceita func(rune) bool) string {
	if !m.terminal.TeclaDireta {
		m.terminal.Tecla() // o Enter que veio junto com a tecla do menu
	}
	var digitado []rune
	for {
		tecla := m.terminal.Tecla()
		switch {
		case tecla == teclaEnter:
			return string(digitado)
		case tecla == teclaEsc || tecla == teclaFim:
			return ""
		case tecla == teclaApagar || tecla == '\b':
			if len(digitado) > 0 {
				digitado = digitado[:len(digitado)-1]
				m.ecoar("\b \b")
			}
		case len(digitado) < limite && aceita(tecla):
			digitado = append(digitado, tecla)
			m.ecoar(string(tecla))
		}
	}
}

func (m *interativo) ecoar(texto string) {
	if m.terminal.TeclaDireta {
		fmt.Print(texto)
	}
}

// arquivoMudou compara o conteúdo, e não a data, para não reavaliar quando nada mudou de fato.
func (m *interativo) arquivoMudou() bool {
	// O erro é de propósito ignorado: o arquivo some por um instante quando o editor salva trocando-o.
	lido, err := os.ReadFile(m.atual.Arquivo())
	if err != nil || bytes.Equal(lido, m.conteudo) {
		return false
	}
	// O editor pode estar no meio da gravação: espera o conteúdo parar de mudar.
	for {
		time.Sleep(estabilizar)
		denovo, errDenovo := os.ReadFile(m.atual.Arquivo())
		if err == nil && errDenovo == nil && bytes.Equal(lido, denovo) {
			return true
		}
		lido, err = denovo, errDenovo
	}
}
