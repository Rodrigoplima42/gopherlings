// Package teste tem a verificação usada pelos exercícios.
package teste

import (
	"fmt"
	"math"
	"os"
	"reflect"
	"runtime"
	"runtime/debug"
	"strings"
)

func init() {
	// O padrão é 1 GB: uma recursão sem fim ocuparia a memória do computador antes de cair.
	debug.SetMaxStack(32 << 20)
}

// Igual confere se o valor obtido é o esperado. O primeiro que não for encerra o programa.
func Igual[T any](obtido, esperado T) {
	descricao := argumento()
	if saoIguais(obtido, esperado) {
		fmt.Println("✓ " + descricao)
		return
	}
	fmt.Println("✗ " + descricao)
	fmt.Println("    esperado: " + mostrar(esperado))
	fmt.Println("    obtido:   " + mostrar(obtido))
	os.Exit(1)
}

func saoIguais(a, b any) bool {
	// Ignora o erro de arredondamento dos números com casas decimais.
	x, xDecimal := a.(float64)
	y, yDecimal := b.(float64)
	if xDecimal && yDecimal {
		return math.Abs(x-y) < 1e-9
	}
	// Um slice nil e um vazio aparecem iguais na tela, então valem como iguais.
	if va, vb := reflect.ValueOf(a), reflect.ValueOf(b); va.Kind() == reflect.Slice &&
		vb.Kind() == reflect.Slice && va.Len() == 0 && vb.Len() == 0 {
		return true
	}
	return reflect.DeepEqual(a, b)
}

func mostrar(valor any) string {
	switch v := valor.(type) {
	case nil:
		return "nil"
	case error:
		return fmt.Sprintf("o erro %q", v.Error())
	case float64:
		return fmt.Sprint(v)
	}
	return strings.ReplaceAll(fmt.Sprintf("%#v", valor), "main.", "")
}

// argumento devolve o primeiro argumento de Igual como está escrito no exercício: assim,
// teste.Igual(dobro(4), 8) se descreve sozinho como "dobro(4)".
func argumento() string {
	_, arquivo, linha, _ := runtime.Caller(2)
	fonte, err := os.ReadFile(arquivo)
	linhas := strings.Split(string(fonte), "\n")
	if err != nil || linha > len(linhas) {
		return fmt.Sprintf("linha %d", linha)
	}
	_, resto, achou := strings.Cut(linhas[linha-1], "teste.Igual(")
	if !achou {
		return fmt.Sprintf("linha %d", linha)
	}
	abertos, aspas := 0, rune(0)
	for i, c := range resto {
		switch {
		case aspas != 0:
			if c == aspas {
				aspas = 0
			}
		case c == '"' || c == '\'' || c == '`':
			aspas = c
		case strings.ContainsRune("([{", c):
			abertos++
		case strings.ContainsRune(")]}", c):
			abertos--
		case c == ',' && abertos == 0:
			return resto[:i]
		}
	}
	return strings.TrimSpace(resto)
}
