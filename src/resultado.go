package main

// Situacao é o que aconteceu ao compilar e rodar um exercício.
type Situacao int

const (
	Passou Situacao = iota
	NaoCompila
	Suspeito // compila, mas o go vet apontou um engano
	Falhou   // uma verificação do pacote teste não bateu
	Caiu     // um panic ou outro erro fatal derrubou o programa
	SaidaDiferente
	NaoTermina // estourou o tempo ou imprimiu sem parar
)

type Resultado struct {
	Situacao Situacao
	Erros    []Erro // do compilador ou do go vet; em Caiu, só o que derrubou o programa
	Saida    string
	Esperada string
}

// Erro é um problema em um ponto do exercício. A linha é 0 quando não é de nenhuma específica.
type Erro struct {
	Mensagem string
	Linha    int
	Coluna   int
	Trecho   string
}
