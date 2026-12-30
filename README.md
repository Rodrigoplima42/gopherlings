<p align="center">
  <img src="logo.svg" alt="gopherlings" width="520">
</p>

100 exercícios curtos para aprender o básico de Go. Cada um é um programa
quebrado ou incompleto: você conserta, salva e vê o resultado na hora. É irmão
do javalings, do cpplings e do sharplings.

> [!IMPORTANT]
> - **Tudo aqui foi gerado por IA:** o código, os exercícios, as soluções, as
>   dicas, a teoria, a logo e este texto, com o Claude Code, da Anthropic. Pode
>   haver erros.
> - **Só funciona em Linux.**
> - **Inspirado no [rustlings](https://github.com/rust-lang/rustlings)**, os
>   exercícios de Rust que deram origem à ideia. Este projeto não é oficial nem
>   tem ligação com ele.

Precisa do Go 1.27 ou mais novo. Não há mais nada para instalar.

**Para ler ou imprimir:** a teoria deste curso também está em uma [apostila em PDF](https://github.com/Rodrigoplima42/buglings-curse/blob/main/pdf/apostila-go.pdf), com desenhos. A numeração é a mesma dos exercícios.

## Como usar

```sh
git clone https://github.com/Rodrigoplima42/gopherlings.git
cd gopherlings
./gopherlings
```

Deixe o programa aberto em um terminal e edite, no seu editor, o arquivo que
ele indicar dentro de `exercicios/`. A cada vez que você salva, ele compila e
roda de novo. Na primeira vez, ele leva alguns segundos para compilar a si
mesmo.

A pasta `exercicios/` é criada na primeira vez que você roda. Ela e o seu
progresso ficam só no seu computador: o git ignora os dois.

| Tecla | O que faz |
|-------|-----------|
| `d` | **Dica.** Explica em português o erro atual e mostra uma dica. Aperte de novo para a próxima, cada vez mais direta |
| `e` | **Teoria.** Explica o que está por trás do exercício, com outro exemplo e os enganos mais comuns. Aperte de novo para voltar |
| `n` | Vai para o próximo, depois que o exercício passa |
| `p` | Pula o exercício e deixa para depois |
| `l` | Mostra o progresso e permite ir para qualquer exercício |
| `r` | Recomeça o exercício do zero (pede confirmação) |
| `t` | Reseta tudo: devolve todos os exercícios ao original e zera o progresso (pede para digitar `sim`) |
| `s` | Sai. O progresso fica salvo |

Também há comandos avulsos, como `./gopherlings rodar 12`,
`./gopherlings dica 12` e `./gopherlings teoria 12`. Veja todos com
`./gopherlings ajuda`.

Abra no editor a pasta `gopherlings`, e não um arquivo solto: é assim que ele
encontra o pacote `teste`. Cada exercício também é um programa completo:
`go run ./exercicios/01_comecando/ex001_ola_mundo` funciona.

## O que ele reprova além do normal

Todo exercício passa também pelo `go vet`, a ferramenta do próprio Go que aponta
enganos que compilam, como um `%d` que recebe um texto no `Printf`.

## Temas

| Exercícios | Tema |
|-----------|------|
| 1 a 5 | Primeiros passos |
| 6 a 15 | Variáveis e tipos |
| 16 a 21 | Operadores |
| 22 a 28 | Condicionais |
| 29 a 35 | Laços |
| 36 a 46 | Funções |
| 47 a 56 | Strings e leitura do teclado |
| 57 a 65 | Arrays e slices |
| 66 a 70 | Maps |
| 71 a 74 | Ponteiros |
| 75 a 82 | Structs e métodos |
| 83 a 87 | Interfaces |
| 88 e 89 | Genéricos |
| 90 a 95 | Erros, `defer` e `panic` |
| 96 a 99 | Goroutines, canais e `Mutex` |
| 100 | Desafio final |

## Como mexer no conteúdo

- `conteudo/originais`: os exercícios como o aluno os recebe. São copiados para
  `exercicios/`, e só o que ainda não existe lá é copiado.
- `conteudo/solucoes`: uma solução para cada exercício.
- `conteudo/dicas`: as dicas, da mais leve à mais direta, separadas por `~`.
- `conteudo/teoria`: a teoria de cada exercício. A primeira linha é o título, e as
  linhas recuadas com 4 espaços são código.
- `teste/teste.go`: a verificação que os exercícios usam.
- `src/explicador.go`: a explicação de cada erro.
- `src/realce.go`: as cores dos exemplos de código da teoria.
- `logo.svg` e `icone.svg`: a logo, com e sem o nome.

A ordem é a do nome das pastas. No cabeçalho de um exercício, o bloco
`// Saída esperada:` é comparado com o que o programa imprime, e o bloco
`// Entrada do programa:` é o que ele recebe como se fosse digitado.

Depois de mudar algo, rode `./gopherlings validar`, ou
`./gopherlings validar 12 13` para conferir só alguns: ele confere se todo
original falha, se toda solução passa, se todo erro tem explicação e se nenhuma
teoria está faltando. O código do próprio gopherlings é recompilado sozinho
quando muda.

## Licença

[MIT](LICENSE). Você pode usar, modificar e distribuir à vontade, mantendo o aviso
da licença. O projeto é entregue como está, sem nenhuma garantia, e o autor não
se responsabiliza por problemas causados pelo uso.
