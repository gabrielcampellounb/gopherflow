# GopherFlow

GopherFlow é uma linguagem funcional para explorar transformações de dados em um interpretador escrito em Go. Um programa combina expressões, funções e operações de fluxo; a CLI executa um arquivo `.gf` e imprime o valor final.

O projeto foi desenvolvido para a disciplina de Linguagens de Programação da Universidade de Brasília (UnB). Use os caminhos abaixo para aprender a linguagem ou estudar sua implementação:

| Quero… | Comece por |
| --- | --- |
| Executar o interpretador | [Instalação e execução](comecando.md) |
| Aprender a linguagem | [Tutorial para iniciantes](tutorial.md) |
| Processar CSV | [Pipelines e CSV](dados/pipelines.md) |
| Consultar cada operação | [Biblioteca padrão](dados/biblioteca.md) |
| Entender o código Go | [Arquitetura](implementacao/arquitetura.md) |
| Verificar o projeto | [Testes e validação](qualidade/testes.md) |

## Em poucas linhas

```gopherflow
[1, 2, 3, 4]
|> filter(fn(n) => n % 2 == 0)
|> map(fn(n) => n * n)
|> reduce(0, fn(soma, n) => soma + n);
```

O resultado é `20`: filtra `2` e `4`, calcula `4` e `16` e soma ambos. `|>` passa o valor à esquerda como primeiro argumento da operação à direita.

!!! note "Dois nomes, papéis diferentes"
    **GopherFlow** é a linguagem interpretada. **Go** é a linguagem em que o interpretador foi implementado. [Entenda a escolha de Go](implementacao/go.md).

A [especificação integral da linguagem](https://github.com/gabrielcampellounb/gopherflow/blob/main/LANGUAGE.md) permanece no repositório. O [guia de estudo em PDF](GopherFlow-guia-de-estudo.pdf) detalha a arquitetura em uma revisão anterior; confira o código atual ao estudar pontos que possam ter mudado. O roteiro de apresentação do PDF prevê 15 a 20 minutos, mas o vídeo final desta disciplina tem limite de 10 minutos.
