package main

import (
	"bytes"
	"cmp"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	limiteCompilacao = 2 * time.Minute // a primeira compilação de todas é a mais demorada
	limiteExecucao   = 5 * time.Second
	limiteSaida      = 50_000 // bytes

	// Memória em KB e tempo de processador em segundos. O segundo só serve para o caso de o
	// gopherlings ser morto e deixar para trás um exercício que não termina.
	comLimites = `ulimit -v 2000000; ulimit -t 20; exec "$0"`
)

// Executor compila os exercícios e os roda em outro processo, para que nada neles derrube o
// gopherlings.
type Executor struct {
	raiz       string
	temporario string
}

func novoExecutor(raiz string) (*Executor, error) {
	temporario, err := os.MkdirTemp("", "gopherlings-")
	return &Executor{raiz, temporario}, err
}

func (x *Executor) Fechar() { os.RemoveAll(x.temporario) }

// Avaliar compila e roda a fonte, que é o arquivo do aluno, o original ou a solução do exercício.
func (x *Executor) Avaliar(e *Exercicio, fonte string) (Resultado, error) {
	pasta, err := os.MkdirTemp(x.temporario, e.Nome)
	if err != nil {
		return Resultado{}, err
	}
	defer os.RemoveAll(pasta)
	programa := filepath.Join(pasta, "programa")

	// O vet demora quase o mesmo que a compilação, então os dois rodam juntos.
	var compilador, vet string
	var erroCompilador, erroVet error
	var espera sync.WaitGroup
	espera.Go(func() { compilador, erroCompilador = x.comandoGo("build", "-ldflags=-w", "-o", programa, fonte) })
	espera.Go(func() { vet, erroVet = x.comandoGo("vet", fonte) })
	espera.Wait()

	if erroCompilador != nil {
		return x.reprovado(NaoCompila, compilador, fonte)
	}
	if erroVet != nil {
		return x.reprovado(Suspeito, vet, fonte)
	}
	return x.rodar(e, fonte, programa)
}

// comandoGo devolve o que o comando imprimiu. Ele trabalha sobre a pasta da fonte, e não sobre o
// arquivo, para dar o mesmo resultado que o aluno teria no editor.
func (x *Executor) comandoGo(argumentos ...string) (string, error) {
	ultimo := len(argumentos) - 1
	argumentos[ultimo] = filepath.Dir(argumentos[ultimo])
	ctx, cancelar := context.WithTimeout(context.Background(), limiteCompilacao)
	defer cancelar()
	comando := exec.CommandContext(ctx, "go", argumentos...)
	comando.Dir = x.raiz
	comando.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
	saida, err := comando.CombinedOutput()
	return string(saida), err
}

func (x *Executor) reprovado(situacao Situacao, mensagens, fonte string) (Resultado, error) {
	codigo, err := os.ReadFile(fonte)
	if err != nil {
		return Resultado{}, err
	}
	erros := lerErros(mensagens, linhasDe(codigo))
	if len(erros) == 0 {
		// Sem linha: falta a main, por exemplo, ou é o próprio Go que está com algum problema.
		mensagens = regexp.MustCompile(`(?m)^#.*\n`).ReplaceAllString(mensagens, "")
		erros = []Erro{{Mensagem: strings.TrimSpace(mensagens)}}
	}
	return Resultado{Situacao: situacao, Erros: erros}, nil
}

var (
	// exercicios/01_comecando/ex001_ola_mundo/main.go:12:5: undefined: x
	formatoErro = regexp.MustCompile(`^(?:vet: )?.*?main\.go:(\d+):(?:(\d+):)? (.*)$`)
	// Costumam ser só consequência de outro erro.
	formatoSobra = regexp.MustCompile(`^declared and not used|imported and not used`)
)

func lerErros(mensagens string, codigo []string) []Erro {
	var erros []Erro
	for linha := range strings.Lines(mensagens) {
		linha = strings.TrimRight(linha, "\n")
		if partes := formatoErro.FindStringSubmatch(linha); partes != nil {
			numero, _ := strconv.Atoi(partes[1])
			coluna, _ := strconv.Atoi(partes[2])
			erros = append(erros, erroEm(codigo, numero, coluna, partes[3]))
		} else if len(erros) > 0 && strings.HasPrefix(linha, "\t") {
			// Continuação do anterior, como o "have" e o "want" de uma chamada errada.
			erros[len(erros)-1].Mensagem += "\n" + strings.Replace(linha, "\t", "    ", 1)
		}
	}
	slices.SortStableFunc(erros, func(a, b Erro) int {
		return cmp.Compare(peso(a), peso(b))
	})
	return erros
}

func peso(e Erro) int {
	if formatoSobra.MatchString(e.Mensagem) {
		return 1
	}
	return 0
}

func erroEm(codigo []string, linha, coluna int, mensagem string) Erro {
	if linha < 1 || linha > len(codigo) {
		return Erro{Mensagem: mensagem}
	}
	trecho := codigo[linha-1]
	// O Go conta a coluna em bytes, e uma letra com acento ocupa dois.
	if coluna > 0 && coluna <= len(trecho) {
		coluna = utf8.RuneCountInString(trecho[:coluna-1]) + 1
	}
	return Erro{Mensagem: mensagem, Linha: linha, Coluna: coluna, Trecho: trecho}
}

func (x *Executor) rodar(e *Exercicio, fonte, programa string) (Resultado, error) {
	ctx, cancelar := context.WithTimeout(context.Background(), limiteExecucao)
	defer cancelar()
	saida := &captura{encheu: cancelar}
	erros := &captura{encheu: cancelar}

	comando := exec.CommandContext(ctx, "sh", "-c", comLimites, programa)
	comando.Dir = filepath.Dir(programa)
	comando.Env = append(os.Environ(), "GOTRACEBACK=single", "GODEBUG=", "GOMAXPROCS=4")
	comando.Stdin = strings.NewReader(e.Entrada())
	comando.Stdout, comando.Stderr = saida, erros
	comando.WaitDelay = time.Second
	err := comando.Run()

	if ctx.Err() != nil {
		return Resultado{Situacao: NaoTermina, Saida: saida.String() + erros.String()}, nil
	}
	if queda, antes, caiu := lerQueda(erros.String(), fonte); caiu {
		return Resultado{Situacao: Caiu, Erros: []Erro{queda}, Saida: normalizar(saida.String() + antes)}, nil
	}
	obtida := normalizar(saida.String() + erros.String())
	if err != nil {
		return Resultado{Situacao: Falhou, Saida: obtida}, nil
	}
	esperada, existe := e.SaidaEsperada()
	if existe && normalizar(esperada) != obtida {
		return Resultado{Situacao: SaidaDiferente, Saida: obtida, Esperada: normalizar(esperada)}, nil
	}
	return Resultado{Situacao: Passou, Saida: obtida}, nil
}

var (
	inicioQueda  = regexp.MustCompile(`(?m)^(?:panic|fatal error): `)
	enderecoReal = regexp.MustCompile(`\n\[signal .*`)
)

// lerQueda procura a mensagem de um panic ou erro fatal no que o programa escreveu em stderr, e
// separa dela o que o próprio programa tinha escrito antes.
func lerQueda(erros, fonte string) (queda Erro, antes string, caiu bool) {
	onde := inicioQueda.FindStringIndex(erros)
	if onde == nil {
		return Erro{}, "", false
	}
	mensagem, pilha, _ := strings.Cut(erros[onde[0]:], "\n\n")
	mensagem = enderecoReal.ReplaceAllString(mensagem, "")
	antes, _, _ = strings.Cut(erros[:onde[0]], "runtime: ")

	codigo, err := os.ReadFile(fonte)
	if err != nil {
		return Erro{Mensagem: mensagem}, antes, true
	}
	// A primeira linha da pilha que é do exercício, e não do Go nem do pacote teste.
	local := regexp.MustCompile(regexp.QuoteMeta(fonte) + `:(\d+)`).FindStringSubmatch(pilha)
	if local == nil {
		return Erro{Mensagem: mensagem}, antes, true
	}
	linha, _ := strconv.Atoi(local[1])
	return erroEm(linhasDe(codigo), linha, 0, mensagem), antes, true
}

func linhasDe(codigo []byte) []string { return strings.Split(string(codigo), "\n") }

// captura guarda o que o programa imprime e avisa quando passa do limite.
type captura struct {
	texto  bytes.Buffer // embutido, o ReadFrom dele seria usado no lugar do Write
	encheu func()
}

func (c *captura) String() string { return c.texto.String() }

func (c *captura) Write(pedaco []byte) (int, error) {
	if c.texto.Len() > limiteSaida {
		c.encheu()
		return len(pedaco), nil
	}
	return c.texto.Write(pedaco)
}

// normalizar ignora espaços no fim das linhas e linhas em branco no fim do texto.
func normalizar(texto string) string {
	linhas := strings.Split(strings.ReplaceAll(texto, "\r\n", "\n"), "\n")
	for i := range linhas {
		linhas[i] = strings.TrimRight(linhas[i], " \t")
	}
	return strings.TrimRight(strings.Join(linhas, "\n"), "\n")
}
