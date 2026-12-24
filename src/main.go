// O gopherlings mostra um exercício de Go por vez e o reavalia sempre que o arquivo é salvo.
package main

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
)

const ajuda = `Uso: ./gopherlings [comando]

  (sem comando)       modo interativo: reavalia a cada vez que você salva o arquivo
  rodar [n]           avalia um exercício uma vez
  dica [n] [quantas]  mostra a primeira dica, ou as primeiras "quantas"
  teoria [n]          explica a teoria por trás do exercício
  lista               mostra todos os exercícios e o que já foi feito
  recomecar <n>       devolve o exercício ao estado original
  validar [n...]      confere o conteúdo do curso, todo ou só estes (para quem edita os exercícios)
  ajuda               mostra este texto

Sem o número, rodar, dica e teoria usam o primeiro exercício pendente.`

func main() {
	comando, argumentos := "", []string{}
	if len(os.Args) > 1 {
		comando, argumentos = os.Args[1], os.Args[2:]
	}
	if comando == "ajuda" || comando == "-h" || comando == "--help" {
		fmt.Println(ajuda)
		return
	}
	certo, err := executar(comando, argumentos)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	if err != nil || !certo {
		os.Exit(1)
	}
}

// executar devolve se deu certo: em rodar, se o exercício passou; em validar, se não há problemas.
func executar(comando string, argumentos []string) (certo bool, err error) {
	raiz, err := filepath.Abs(os.Getenv("GOPHERLINGS_RAIZ"))
	if err != nil {
		return false, err
	}
	curso, err := abrirCurso(raiz)
	if err != nil {
		return false, err
	}
	if err := curso.PrepararExercicios(); err != nil {
		return false, err
	}
	executor, err := novoExecutor(raiz)
	if err != nil {
		return false, err
	}
	defer executor.Fechar()

	var terminal *Terminal
	if comando == "" {
		terminal = abrirTerminal()
		defer terminal.Fechar()
	}
	aoInterromper(func() {
		if terminal != nil {
			terminal.Fechar()
		}
		executor.Fechar()
	})

	switch comando {
	case "":
		inicial := curso.PrimeiroPendente()
		if inicial == nil {
			// Com tudo feito, abre no último: é pelo menu que se revê um exercício ou se reseta tudo.
			inicial = curso.Exercicios[len(curso.Exercicios)-1]
		}
		m := interativo{curso: curso, executor: executor, terminal: terminal}
		return true, m.Rodar(inicial)

	case "rodar", "dica", "teoria":
		e, err := escolherOuPendente(curso, argumentos)
		if err != nil {
			return false, err
		}
		if e == nil {
			mostrarFim()
			return true, nil
		}
		if comando == "teoria" {
			mostrarCabecalho(curso, e)
			mostrarTeoria(e)
			return true, nil
		}
		resultado, err := executor.Avaliar(e, e.Arquivo())
		if err != nil {
			return false, err
		}
		if comando == "dica" {
			quantas := 1
			if len(argumentos) > 1 {
				if quantas, err = strconv.Atoi(argumentos[1]); err != nil {
					return false, fmt.Errorf("%q não é uma quantidade de dicas", argumentos[1])
				}
			}
			mostrarCabecalho(curso, e)
			mostrarDicas(e, resultado, quantas)
			return true, nil
		}
		passou := resultado.Situacao == Passou
		if passou {
			if err := curso.MarcarFeito(e); err != nil {
				return false, err
			}
		}
		mostrarCabecalho(curso, e)
		mostrarResultado(resultado)
		if passou {
			mostrarSolucao(e)
		}
		return passou, nil

	case "lista":
		mostrarLista(curso)
		return true, nil

	case "recomecar":
		if len(argumentos) == 0 {
			return false, fmt.Errorf("diga qual exercício: ./gopherlings recomecar 12")
		}
		e, err := escolher(curso, argumentos[0])
		if err != nil {
			return false, err
		}
		if err := curso.Recomecar(e); err != nil {
			return false, err
		}
		fmt.Printf("Pronto: %s voltou ao original.\n", caminho(e.Arquivo()))
		return true, nil

	case "validar":
		escolhidos := curso.Exercicios
		if len(argumentos) > 0 {
			escolhidos = nil
		}
		for _, pedido := range argumentos {
			e, err := escolher(curso, pedido)
			if err != nil {
				return false, err
			}
			escolhidos = append(escolhidos, e)
		}
		return validar(escolhidos, executor), nil
	}
	return false, fmt.Errorf("não conheço o comando %q\n\n%s", comando, ajuda)
}

func escolher(c *Curso, pedido string) (*Exercicio, error) {
	if numero, err := strconv.Atoi(pedido); err == nil {
		if e := c.PorNumero(numero); e != nil {
			return e, nil
		}
	}
	return nil, fmt.Errorf("não existe o exercício %q", pedido)
}

// escolherOuPendente devolve o exercício pedido ou, sem pedido, o primeiro pendente. É nil se está
// tudo feito.
func escolherOuPendente(c *Curso, argumentos []string) (*Exercicio, error) {
	if len(argumentos) > 0 {
		return escolher(c, argumentos[0])
	}
	return c.PrimeiroPendente(), nil
}

// aoInterromper arruma a casa antes de sair por Ctrl+C ou por um kill.
func aoInterromper(arrumar func()) {
	sinais := make(chan os.Signal, 1)
	signal.Notify(sinais, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		<-sinais
		arrumar()
		os.Exit(130)
	}()
}
