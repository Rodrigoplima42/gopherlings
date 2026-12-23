package main

import "regexp"

// explicar diz em português, sem jargão, o que o primeiro erro quer dizer. Devolve "" se não
// souber.
func explicar(r Resultado) string {
	if r.Situacao == NaoTermina {
		return `O programa não parou sozinho e precisei encerrá-lo. Procure um laço cuja condição
nunca fica falsa.`
	}
	if len(r.Erros) == 0 {
		return ""
	}
	for _, e := range explicacoes {
		if e.mensagem.MatchString(r.Erros[0].Mensagem) {
			return e.texto
		}
	}
	return ""
}

type explicacao struct {
	mensagem *regexp.Regexp
	texto    string
}

func quando(mensagem, texto string) explicacao {
	return explicacao{regexp.MustCompile(mensagem), texto}
}

// A primeira que servir é a usada, então as mais específicas vêm antes.
var explicacoes = []explicacao{
	// Sintaxe
	quando(`expected 'package'`,
		`Todo arquivo começa com a linha package main. Se ela sumiu por engano, recomece o
exercício.`),
	quando(`unexpected newline in argument list|unexpected (newline|semicolon).*expected \)`,
		`A linha acabou com um parêntese ainda aberto. Falta fechar com ) ou, se a lista
continua na linha de baixo, falta uma vírgula no fim desta.`),
	quando(`unexpected newline in composite literal|unexpected newline in parameter list`,
		`Em uma lista de valores com várias linhas, toda linha termina com vírgula, até a
última.`),
	quando(`unexpected newline, expected \{ after|unexpected semicolon or newline before \{`,
		`A chave { precisa ficar na mesma linha do if, do for ou da func, e não na de baixo.`),
	quando(`unexpected (keyword )?else`,
		`O else precisa ficar na mesma linha da } que fecha o if.`),
	quando(`unexpected (\+\+|--)`,
		`Em Go, ++ e -- são instruções completas. Ficam sozinhos na linha, depois da variável, e
não entram no meio de uma conta.`),
	quando(`non-declaration statement outside function body`,
		`Há uma instrução fora de qualquer função. Do lado de fora só cabem import, var, const,
type e func. Se ela estava dentro de uma função, há uma } sobrando antes dela.`),
	quando(`imports must appear before other declarations`,
		`Os imports vêm logo depois do package, antes de qualquer outro código.`),
	quando(`unexpected EOF|found 'EOF'`,
		`O arquivo acabou antes da hora. Quase sempre falta fechar uma chave }.`),
	quando(`comment not terminated`,
		`Um comentário foi aberto com /* e nunca foi fechado com */.`),
	quando(`newline in string|string not terminated|string literal not terminated`,
		`Um texto entre aspas duplas precisa abrir e fechar na mesma linha.`),
	quando(`more than one character in rune literal|rune literal not terminated|empty rune literal|newline in rune literal`,
		`Aspas simples guardam exatamente um caractere. Para textos, use aspas duplas.`),
	quando(`unknown escape`,
		`Dentro de um texto, a barra invertida começa um código especial, como \n. Essa
combinação não existe.`),
	quando(`invalid character`,
		`Há um símbolo que não faz parte do Go. Acontece muito ao copiar código de um site, que
troca as aspas comuns por aspas curvas.`),
	quando(`cannot use .* as value|cannot use assignment`,
		`Um = sozinho guarda um valor. Para comparar, use ==`),
	quando(`at end of statement`,
		`O Go esperava que a instrução acabasse nesse ponto, mas veio mais coisa. Pode faltar um
símbolo, ou a linha pode não ser código Go.`),
	quando(`^syntax error|^expected `,
		`O Go esperava outra coisa nesse ponto. Olhe um pouco antes de onde ele aponta: costuma
faltar ou sobrar um símbolo, uma chave ou um parêntese.`),

	// Nomes
	quando(`imported and not used`,
		`O pacote foi importado, mas nada dele é usado. Em Go isso é erro: apague o import ou use
o pacote.`),
	quando(`declared and not used`,
		`A variável foi criada, mas ninguém lê o valor dela. Em Go isso é erro. Pode ser um nome
trocado em outro lugar.`),
	quando(`no new variables on left side of :=`,
		`O := cria variáveis, e essa já existe. Para mudar o valor dela, use = sozinho.`),
	quando(`undefined: \w+\.\w+ \(but have|not exported by package|unexported name`,
		`O pacote tem esse nome, mas com outra combinação de maiúsculas e minúsculas. O que um
pacote oferece para fora sempre começa com maiúscula.`),
	quando(`undefined: \w+\.\w+`,
		`O pacote não tem nada com esse nome. Confira a escrita, inclusive as maiúsculas.`),
	quando(`undefined: (fmt|os|strings|strconv|slices|maps|errors|bufio|sync|time|utf8|cmp|math|sort|teste)$`,
		`O programa usa um pacote que não foi importado. Acrescente-o ao import, no começo do
arquivo.`),
	quando(`^undefined: `,
		`O Go não conhece esse nome. Ou ele nunca foi criado, ou está escrito de outro jeito, ou só
existe dentro de outro bloco de chaves.`),
	quando(`is not in std|no required module provides|cannot find module`,
		`Não existe um pacote com esse nome. Confira o que está escrito no import.`),
	quando(`redeclared in this block|already declared|duplicate (case|key|field)`,
		`O mesmo nome ou valor aparece duas vezes no mesmo lugar.`),
	quando(`unknown field`,
		`A struct não tem um campo com esse nome. Compare com a definição dela.`),
	quando(`undefined \(type .* has no field or method`,
		`Esse tipo não tem um campo nem um método com esse nome. Confira a escrita, inclusive as
maiúsculas, na definição do tipo.`),
	quando(`function main is undeclared`,
		`O programa não tem a função main, que é por onde ele começa.`),

	// Interfaces
	quando(`method \w+ has pointer receiver`,
		`O método pertence ao ponteiro (*Tipo), e você passou o valor. Passe o endereço, com &.`),
	quando(`does not (implement|satisfy) .*\(missing method`,
		`Para servir nessa interface, o tipo precisa ter todos os métodos que ela lista. Falta o
que está entre parênteses, ou ele existe com outro nome.`),
	quando(`does not (implement|satisfy) .*wrong type for method`,
		`O método tem o nome certo, mas recebe ou devolve algo diferente do que a interface pede.`),
	quando(`type parameter .* cannot use operator|incomparable types in type set|operator .* not defined on .*type parameter`,
		`O T pode ser qualquer tipo que a regra dele aceite, e nem todos aceitam essa operação.
Escolha uma regra mais exigente.`),
	quando(`does not satisfy`,
		`O tipo usado não cumpre a regra que está entre colchetes na definição.`),
	quando(`cannot infer`,
		`O Go não conseguiu descobrir sozinho qual é o tipo. Diga qual é, entre colchetes, depois do
nome.`),

	// Tipos
	quando(`\(overflows\)|overflows \w+|constant .* overflow`,
		`O número não cabe nesse tipo. Use um tipo maior ou um número menor.`),
	quando(`\(truncated\)|truncated to`,
		`Um tipo inteiro não guarda casas decimais.`),
	quando(`mismatched types`,
		`Os dois lados da conta são de tipos diferentes, e o Go não converte sozinho. Converta um
deles.`),
	quando(`non-boolean condition`,
		`A condição precisa ser verdadeira ou falsa. Faça uma comparação, como x > 0.`),
	quando(`cannot convert .* \(untyped bool value\)|invalid case .* in switch`,
		`O switch compara o valor dele com o de cada case, e os dois precisam ser do mesmo tipo. Se
os cases são condições, o switch não leva valor.`),
	quando(`cannot assign to .*\[.*neither addressable`,
		`Um texto não pode ser alterado por dentro. Crie outro com a mudança que você quer.`),
	quando(`cannot assign to`,
		`Isso não pode receber um novo valor. O caso típico é uma constante, que nunca muda.`),
	quando(`cannot use .* as \*\S+ value`,
		`Aqui é preciso um ponteiro, ou seja, o endereço do valor. Pegue-o com &.`),
	quando(`cannot use .*\[\]\w+\) as \w+ value in argument`,
		`A função quer valores soltos, e você passou um slice inteiro. Se ela aceita vários, use
... depois dele para passá-los um a um.`),
	quando(`cannot use .* as .* value`,
		`O valor é de um tipo, e o lugar em que você o colocou é de outro. O Go diz os dois na
mensagem.`),
	quando(`first argument to append must be a slice|invalid argument: .* for built-in`,
		`Essa função não trabalha com um valor desse tipo.`),
	quando(`invalid argument: index .* out of bounds`,
		`Essa posição não existe. As posições começam em 0, então a última é o tamanho menos 1.`),
	quando(`invalid operation: division by zero`,
		`Não dá para dividir por zero.`),
	quando(`invalid operation`,
		`Essa operação não existe para valores desse tipo.`),

	// Funções
	quando(`missing return`,
		`A função promete devolver um valor, mas há um caminho em que ela chega ao fim sem um
return.`),
	quando(`not enough arguments in call`,
		`A função foi chamada com menos valores do que pede. Em "have" está o que você passou, e em
"want", o que ela quer.`),
	quando(`too many arguments in call`,
		`A função foi chamada com mais valores do que pede. Em "have" está o que você passou, e em
"want", o que ela quer.`),
	quando(`(not enough|too many) return values`,
		`O return não combina com o que a função promete. Em "have" está o que você devolveu, e em
"want", o que ela promete.`),
	quando(`assignment mismatch`,
		`A quantidade de variáveis à esquerda é diferente da de valores à direita. Se você não
precisa de um deles, receba-o com _`),
	quando(`\(no value\) used as value|used as value`,
		`Essa função não devolve nada, então não há o que guardar. Chame-a sozinha na linha.`),
	quando(`is not used$`,
		`O resultado dessa linha não vai para lugar nenhum. Guarde-o em uma variável ou devolva-o
com return.`),

	// go vet
	quando(`conversion from \w+ to string yields`,
		`string(numero) não dá o texto do número: dá o caractere que tem aquele código.`),
	quando(`format %.* has arg .* of wrong type`,
		`O código com % não combina com o tipo do valor: %s é para texto, %d para inteiro, %f para
decimal, e %v serve para tudo.`),
	quando(`format %.* reads arg|call needs \d+ args? but has|call has arguments but no formatting`,
		`A quantidade de códigos com % é diferente da quantidade de valores depois do texto.`),
	quando(`possible (Printf )?formatting directive`,
		`O Println não preenche códigos com %. Para isso, use Printf.`),
	quando(`arg list ends with redundant newline`,
		`O Println já pula linha no fim. Tire o \n.`),
	quando(`unreachable code`,
		`Esta linha nunca vai rodar, porque a função já terminou antes dela. Apague-a.`),
	quando(`self-assignment`,
		`A linha guarda a variável nela mesma, o que não muda nada.`),
	quando(`copies lock|passes lock by value`,
		`Um Mutex ou WaitGroup não pode ser copiado, senão cada cópia tranca por conta própria.
Passe um ponteiro.`),

	// Quedas
	quando(`stack overflow`,
		`Uma função ficou chamando a si mesma sem parar até acabar a memória reservada para isso.`),
	quando(`index out of range`,
		`Você pediu uma posição que não existe. As posições começam em 0, então a última é o
tamanho menos 1.`),
	quando(`slice bounds out of range`,
		`A fatia pedida vai além do tamanho, ou começa depois de onde termina.`),
	quando(`nil pointer dereference`,
		`Você usou um ponteiro que vale nil, ou seja, que não aponta para nada.`),
	quando(`assignment to entry in nil map`,
		`O map foi declarado, mas não criado, e não há onde guardar o valor. Crie-o com make.`),
	quando(`interface conversion`,
		`O valor não é do tipo que você afirmou que ele era.`),
	quando(`integer divide by zero`,
		`Conta impossível: uma divisão inteira por zero.`),
	quando(`all goroutines are asleep`,
		`Todo mundo está parado esperando alguém, e ninguém vai chegar. É o que se chama de
deadlock. Procure um envio sem quem receba, ou o contrário.`),
	quando(`concurrent map`,
		`Várias goroutines mexeram no mesmo map ao mesmo tempo. Proteja-o com um Mutex.`),
	quando(`send on closed channel|close of (closed|nil) channel`,
		`O canal já estava fechado ou nem foi criado. Só quem envia fecha, e uma vez só.`),
	quando(`negative WaitGroup counter|unlock of unlocked`,
		`Algo foi encerrado mais vezes do que começou.`),
	quando(`out of memory|cannot allocate memory`,
		`A memória acabou. Costuma ser uma lista que cresce em um laço sem fim, ou uma função que se
chama sem parar.`),
	quando(`^panic: `,
		`O próprio código chamou panic, que derruba o programa, e ninguém segurou a queda.`),
}
