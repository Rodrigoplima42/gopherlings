package main

import (
	"bufio"
	"fmt"
	"os"
	"syscall"
	"time"
	"unsafe"
)

const (
	teclaFim    = '\uffff'
	teclaEsc    = '\x1b'
	teclaEnter  = '\n'
	teclaApagar = '\x7f'
)

// Terminal lê teclas uma a uma, sem esperar o Enter. Com a entrada redirecionada, cai para o modo
// linha: a tecla vale depois do Enter.
type Terminal struct {
	TeclaDireta bool
	original    syscall.Termios
	teclas      chan rune
}

func abrirTerminal() *Terminal {
	t := &Terminal{teclas: make(chan rune)}
	if modo, err := lerModo(os.Stdin); err == nil {
		t.original = modo
		modo.Lflag &^= syscall.ICANON | syscall.ECHO
		modo.Cc[syscall.VMIN], modo.Cc[syscall.VTIME] = 1, 0
		t.TeclaDireta = mudarModo(os.Stdin, modo) == nil
	}
	go t.lerTeclas()
	return t
}

// Fechar devolve o terminal como estava.
func (t *Terminal) Fechar() {
	if t.TeclaDireta {
		mudarModo(os.Stdin, t.original)
	}
}

// Tecla espera a próxima tecla. No fim da entrada, devolve teclaFim sempre que for chamada.
func (t *Terminal) Tecla() rune {
	if tecla, aberto := <-t.teclas; aberto {
		return tecla
	}
	return teclaFim
}

// TeclaAte desiste se nada for apertado nesse tempo.
func (t *Terminal) TeclaAte(espera time.Duration) (tecla rune, veio bool) {
	select {
	case tecla, aberto := <-t.teclas:
		if !aberto {
			tecla = teclaFim
		}
		return tecla, true
	case <-time.After(espera):
		return 0, false
	}
}

func (t *Terminal) lerTeclas() {
	defer close(t.teclas)
	leitor := bufio.NewReader(os.Stdin)
	for {
		tecla, _, err := leitor.ReadRune()
		if err != nil {
			return
		}
		if tecla == teclaEsc && leitor.Buffered() > 0 {
			// Setas e afins chegam como Esc seguido de outros caracteres, e não valem como comando.
			leitor.Discard(leitor.Buffered())
			continue
		}
		if tecla == '\r' {
			tecla = teclaEnter
		}
		t.teclas <- tecla
	}
}

func (t *Terminal) Limpar() {
	if saidaNoTerminal {
		fmt.Print("\x1b[H\x1b[2J\x1b[3J")
	}
}

func lerModo(arquivo *os.File) (modo syscall.Termios, err error) {
	return modo, ioctl(arquivo, syscall.TCGETS, &modo)
}

func mudarModo(arquivo *os.File, modo syscall.Termios) error {
	return ioctl(arquivo, syscall.TCSETS, &modo)
}

func ioctl(arquivo *os.File, pedido uintptr, modo *syscall.Termios) error {
	_, _, erro := syscall.Syscall(syscall.SYS_IOCTL, arquivo.Fd(), pedido, uintptr(unsafe.Pointer(modo)))
	if erro != 0 {
		return erro
	}
	return nil
}

var (
	saidaNoTerminal = func() bool { _, err := lerModo(os.Stdout); return err == nil }()
	comCor          = saidaNoTerminal && os.Getenv("NO_COLOR") == ""
)

func verde(s string) string    { return cor("32", s) }
func vermelho(s string) string { return cor("31", s) }
func amarelo(s string) string  { return cor("33", s) }
func magenta(s string) string  { return cor("35", s) }
func ciano(s string) string    { return cor("36", s) }
func negrito(s string) string  { return cor("1", s) }
func apagado(s string) string  { return cor("2", s) }

func cor(codigo, s string) string {
	if !comCor {
		return s
	}
	return "\x1b[" + codigo + "m" + s + "\x1b[0m"
}
